package reader

import (
	"encoding/csv"
	"io"
	"os"
)

type CSVReader struct {
	file   *os.File
	reader *csv.Reader
}

func NewCSVReader(path string) (*CSVReader, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	return &CSVReader{
		file:   file,
		reader: csv.NewReader(file),
	}, nil
}

func (r *CSVReader) Close() error {
	return r.file.Close()
}

func (r *CSVReader) ReadBatch(size int) ([][]string, error) {
	records := make([][]string, 0, size)

	for len(records) < size {
		record, err := r.reader.Read()

		if err == io.EOF {
			if len(records) == 0 {
				return nil, io.EOF
			}

			return records, nil
		}

		if err != nil {
			return nil, err
		}

		records = append(records, record)
	}

	return records, nil
}
