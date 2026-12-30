package server

import (
	"bytes"
	"errors"
	"io"
	"os"
)

const reportMemoryLimit = 8 << 20

var (
	errReportSize    = errors.New("export exceeds the file size limit")
	errReportStorage = errors.New("offline export storage unavailable")
)

// reportSpool stores compressed blocks in append order. After a spill only
// the open descriptor can read them. Close also releases large memory buffers.
type reportSpool struct {
	limit, size int64
	buf         bytes.Buffer
	file        *os.File
}

func newReportSpool(maxBytes int64) *reportSpool { return &reportSpool{limit: maxBytes} }

func (s *reportSpool) Size() int64 { return s.size }

func (s *reportSpool) Write(p []byte) (int, error) {
	if s.limit > 0 && int64(len(p)) > s.limit-s.size {
		return 0, errReportSize
	}
	if s.file == nil && s.size+int64(len(p)) > reportMemoryLimit {
		file, err := privateReportFile()
		if err != nil {
			return 0, errReportStorage
		}
		s.file = file
		if _, err := s.buf.WriteTo(file); err != nil {
			return 0, errReportStorage
		}
		s.buf = bytes.Buffer{}
	}
	if s.file == nil {
		s.size += int64(len(p))
		return s.buf.Write(p)
	}
	n, err := s.file.Write(p)
	s.size += int64(n)
	if err != nil {
		return n, errReportStorage
	}
	return n, nil
}

func (s *reportSpool) ReadAt(p []byte, offset int64) (int, error) {
	if s.file == nil {
		return bytes.NewReader(s.buf.Bytes()).ReadAt(p, offset)
	}
	n, err := s.file.ReadAt(p, offset)
	if err != nil && err != io.EOF {
		return n, errReportStorage
	}
	return n, err
}

func (s *reportSpool) Close() error {
	s.buf = bytes.Buffer{}
	if s.file != nil {
		err := s.file.Close()
		s.file = nil
		if err != nil {
			return errReportStorage
		}
	}
	return nil
}
