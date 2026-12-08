// Package storage appends compact per-sample logs and reads rotated history.
package storage

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/usensoz/hyperwatch/internal/analysis"
	h "github.com/usensoz/hyperwatch/internal/hypervisor"
	"github.com/usensoz/hyperwatch/internal/monitor"
)

type Entry struct {
	Time         time.Time           `json:"timestamp"`
	Hypervisor   h.Kind              `json:"hypervisor"`
	Severity     analysis.Severity   `json:"severity"`
	Configured   *uint64             `json:"configured_guest_ram_bytes"`
	GuestVisible *uint64             `json:"guest_visible_ram_bytes"`
	Reservation  *uint64             `json:"memory_reservation_bytes"`
	Limit        *uint64             `json:"memory_limit_bytes"`
	LimitState   h.Availability      `json:"memory_limit_state"`
	Shares       *uint64             `json:"memory_shares"`
	Balloon      *uint64             `json:"balloon_bytes"`
	Swap         *uint64             `json:"hypervisor_swap_bytes"`
	Available    *uint64             `json:"guest_available_bytes"`
	Utilization  *float64            `json:"guest_utilization_percent"`
	Transition   *monitor.Transition `json:"transition,omitempty"`
}

func Record(s h.Sample, a analysis.Assessment, transition *monitor.Transition) Entry {
	return Entry{
		Time: s.Time, Hypervisor: s.Hypervisor.Kind, Severity: a.Severity,
		Configured: s.Metrics[h.Configured].Value, GuestVisible: s.Metrics[h.GuestTotal].Value,
		Reservation: s.Metrics[h.Reservation].Value, Limit: s.Metrics[h.Limit].Value,
		LimitState: s.Metrics[h.Limit].State, Shares: s.Metrics[h.Shares].Value,
		Balloon: s.Metrics[h.Balloon].Value, Swap: s.Metrics[h.Swap].Value,
		Available: s.Metrics[h.Available].Value, Utilization: a.GuestUtilization,
		Transition: transition,
	}
}

type Store struct {
	Dir         string
	Format      string
	RotateBytes int64
	Keep        int
}

func (s Store) basePath() string {
	if s.Format == "csv" {
		return filepath.Join(s.Dir, "history.csv")
	}
	return filepath.Join(s.Dir, "history.jsonl")
}

func (s Store) Writer() (*Writer, error) {
	if err := os.MkdirAll(s.Dir, 0700); err != nil {
		return nil, err
	}
	lock, err := acquire(s.basePath()+".lock", true, false)
	if err != nil {
		return nil, err
	}
	var file *os.File
	defer func() {
		if file == nil {
			_ = lock.Close()
		}
	}()
	file, err = openSegment(s.basePath())
	if err != nil {
		return nil, err
	}
	return &Writer{store: s, lock: lock, file: file}, nil
}

type Writer struct {
	store Store
	lock  *os.File
	file  *os.File
}

func (w *Writer) Close() error {
	var err error
	if w.file != nil {
		err = w.file.Close()
		w.file = nil
	}
	if w.lock != nil {
		err = errors.Join(err, w.lock.Close())
		w.lock = nil
	}
	return err
}

func (w *Writer) Append(entry Entry) error {
	if w.file == nil {
		return errors.New("history writer is closed")
	}
	row, err := encode(entry, w.store.Format)
	if err != nil {
		return err
	}
	info, err := w.file.Stat()
	if err != nil {
		return err
	}
	size := info.Size()
	if size > 0 && size+int64(len(row)) > w.store.RotateBytes {
		if err := w.rotate(); err != nil {
			return err
		}
		size = 0
	}
	if size == 0 && w.store.Format == "csv" {
		row = append([]byte(csvHeader+"\n"), row...)
	}
	if n, err := w.file.Write(row); err != nil || n != len(row) {
		if err == nil {
			err = io.ErrShortWrite
		}
		return errors.Join(err, w.file.Truncate(size))
	}
	return nil
}

func (w *Writer) rotate() error {
	lock, err := acquire(w.store.basePath()+".rotation", true, true)
	if err != nil {
		return err
	}
	defer lock.Close()
	err = w.file.Close()
	w.file = nil
	if err != nil {
		return err
	}
	base := w.store.basePath()
	if w.store.Keep == 0 {
		if err := os.Remove(base); err != nil {
			return err
		}
	} else {
		for index := w.store.Keep; index > 0; index-- {
			from, to := segment(base, index-1), segment(base, index)
			if err := os.Rename(from, to); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
	}
	w.file, err = openSegment(base)
	return err
}

func segment(base string, index int) string {
	if index == 0 {
		return base
	}
	return base + "." + strconv.Itoa(index)
}

// Remove a crash-truncated final row before appending. Valid rows are bounded.
// Open files afresh after rotation for Windows rename compatibility.
func openSegment(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0600)
	if err != nil {
		return nil, err
	}
	if err := trimTail(f); err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
}

func trimTail(f *os.File) error {
	info, err := f.Stat()
	if err != nil || info.Size() == 0 {
		return err
	}
	const maxRow = 8192
	start := info.Size() - maxRow
	if start < 0 {
		start = 0
	}
	buf := make([]byte, info.Size()-start)
	if _, err := f.ReadAt(buf, start); err != nil {
		return err
	}
	if buf[len(buf)-1] == '\n' {
		return nil
	}
	index := bytes.LastIndexByte(buf, '\n')
	if index < 0 && start > 0 {
		return errors.New("history contains an oversized unterminated row")
	}
	return f.Truncate(start + int64(index+1))
}

func (s Store) Read(visit func(Entry) error) error {
	base := s.basePath()
	if _, err := os.Stat(s.Dir); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	// Keep a shared lock while reading a consistent rotation snapshot. Regular sample appends continue while reading.
	lock, err := acquire(base+".rotation", false, true)
	if err != nil {
		return err
	}
	defer lock.Close()
	files, err := s.openHistory(base)
	if err != nil {
		return err
	}
	defer closeSegments(files)
	for _, file := range files {
		if err := readSegment(file, s.Format, visit); err != nil {
			return err
		}
	}
	return nil
}

type historySegment struct {
	path string
	file *os.File
	size int64
}

func closeSegments(files []historySegment) {
	for _, file := range files {
		_ = file.file.Close()
	}
}

func (s Store) openHistory(base string) ([]historySegment, error) {
	files := make([]historySegment, 0, s.Keep+1)
	for index := s.Keep; index >= 0; index-- {
		path := segment(base, index)
		f, err := openRead(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			closeSegments(files)
			return nil, err
		}
		info, err := f.Stat()
		if err != nil {
			_ = f.Close()
			closeSegments(files)
			return nil, err
		}
		files = append(files, historySegment{path, f, info.Size()})
	}
	return files, nil
}

func readSegment(segment historySegment, format string, visit func(Entry) error) error {
	reader := bufio.NewReaderSize(io.LimitReader(segment.file, segment.size), 8192)
	line := 0
	for {
		data, err := reader.ReadSlice('\n')
		if errors.Is(err, io.EOF) {
			return nil // A crash or an append was observed partway through its final row.
		}
		if err != nil {
			return err
		}
		line++
		if format == "csv" && line == 1 {
			if strings.TrimSpace(string(data)) != csvHeader {
				return fmt.Errorf("invalid CSV history header in %s", filepath.Base(segment.path))
			}
			continue
		}
		entry, err := decode(data, format)
		if err != nil {
			return fmt.Errorf("%s row %d: %w", filepath.Base(segment.path), line, err)
		}
		if err := visit(entry); err != nil {
			return err
		}
	}
}

const csvHeader = "timestamp,hypervisor,severity,balloon_bytes,hypervisor_swap_bytes,guest_available_bytes,guest_utilization_percent,previous_severity,recovery,configured_guest_ram_bytes,guest_visible_ram_bytes,memory_reservation_bytes,memory_limit_bytes,memory_limit_state,memory_shares"

func encode(e Entry, format string) ([]byte, error) {
	var buf bytes.Buffer
	if format != "csv" {
		err := json.NewEncoder(&buf).Encode(e)
		return buf.Bytes(), err
	}
	previous, recovery := "", ""
	if e.Transition != nil {
		previous = string(e.Transition.Previous)
		recovery = strconv.FormatBool(e.Transition.Recovery)
	}
	writer := csv.NewWriter(&buf)
	err := writer.Write([]string{e.Time.Format(time.RFC3339Nano), string(e.Hypervisor), string(e.Severity),
		integer(e.Balloon), integer(e.Swap), integer(e.Available), decimal(e.Utilization), previous, recovery,
		integer(e.Configured), integer(e.GuestVisible), integer(e.Reservation), integer(e.Limit), string(e.LimitState), integer(e.Shares)})
	writer.Flush()
	return buf.Bytes(), errors.Join(err, writer.Error())
}

func decode(data []byte, format string) (Entry, error) {
	var e Entry
	if format != "csv" {
		err := json.Unmarshal(data, &e)
		return e, err
	}
	reader := csv.NewReader(bytes.NewReader(data))
	reader.FieldsPerRecord = 15
	row, err := reader.Read()
	if err != nil {
		return e, err
	}
	e.Time, err = time.Parse(time.RFC3339Nano, row[0])
	if err != nil {
		return e, err
	}
	e.Hypervisor = h.Kind(row[1])
	e.Severity = analysis.Severity(row[2])
	for _, number := range []struct {
		column int
		target **uint64
	}{
		{3, &e.Balloon}, {4, &e.Swap}, {5, &e.Available}, {9, &e.Configured},
		{10, &e.GuestVisible}, {11, &e.Reservation}, {12, &e.Limit}, {14, &e.Shares},
	} {
		if value := row[number.column]; value != "" {
			parsed, err := strconv.ParseUint(value, 10, 64)
			if err != nil {
				return e, err
			}
			*number.target = &parsed
		}
	}
	e.LimitState = h.Availability(row[13])
	if row[6] != "" {
		value, err := strconv.ParseFloat(row[6], 64)
		if err != nil || value < 0 || value > 100 || value != value {
			return e, errors.New("invalid guest utilization percentage")
		}
		e.Utilization = &value
	}
	if row[7] != "" {
		recovery, err := strconv.ParseBool(row[8])
		if err != nil {
			return e, err
		}
		e.Transition = &monitor.Transition{Previous: analysis.Severity(row[7]), Current: e.Severity, Recovery: recovery}
	}
	return e, nil
}

func integer(value *uint64) string {
	if value == nil {
		return ""
	}
	return strconv.FormatUint(*value, 10)
}

func decimal(value *float64) string {
	if value == nil {
		return ""
	}
	return strconv.FormatFloat(*value, 'g', -1, 64)
}
