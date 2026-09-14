package csvimportstages

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

var (
	errParse  = errors.New("malformed row")
	errInsert = errors.New("duplicate contact")
)

func cancelled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// parse rejects any row without an "@".
func parse(line int, raw string) (Contact, error) {
	if !strings.Contains(raw, "@") {
		return Contact{}, errParse
	}
	return Contact{Line: line, Email: raw}, nil
}

// insert rejects any contact whose address starts with "dup".
func insert(_ context.Context, c Contact) (string, error) {
	if strings.HasPrefix(c.Email, "dup") {
		return "", errInsert
	}
	return "row" + strconv.Itoa(c.Line) + ":" + c.Email, nil
}

func TestImportContacts(t *testing.T) {
	live := context.Background()

	cases := []struct {
		name    string
		ctx     context.Context
		lines   []string
		want    []string
		wantErr error
	}{
		{"two_rows", live, []string{"a@x", "b@x"},
			[]string{"row1:a@x", "row2:b@x"}, nil},
		{"file_order_kept", live, []string{"z@x", "a@x", "m@x"},
			[]string{"row1:z@x", "row2:a@x", "row3:m@x"}, nil},
		{"single_row", live, []string{"solo@x"}, []string{"row1:solo@x"}, nil},
		{"parse_failure", live, []string{"a@x", "nope", "c@x"}, nil, errParse},
		{"insert_failure", live, []string{"a@x", "dup@x"}, nil, errInsert},
		{"empty_upload", live, nil, nil, nil},
		{"upload_aborted", cancelled(), []string{"a@x"}, nil, context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ImportContacts(tc.ctx, tc.lines, parse, insert)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ImportContacts() error = %v, want %v", err, tc.wantErr)
			}
			if err != nil {
				if got != nil {
					t.Fatalf("ImportContacts() = %v, want nil results on error", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ImportContacts() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestImportContactsStopsReadingAfterBadRow(t *testing.T) {
	const n = 400
	lines := make([]string, n)
	for i := range lines {
		lines[i] = "user" + strconv.Itoa(i) + "@x"
	}
	lines[1] = "malformed-row"

	var parsed atomic.Int64
	_, err := ImportContacts(context.Background(), lines, func(line int, raw string) (Contact, error) {
		parsed.Add(1)
		return parse(line, raw)
	}, insert)

	if !errors.Is(err, errParse) {
		t.Fatalf("ImportContacts() error = %v, want %v", err, errParse)
	}
	if got := parsed.Load(); got > 3 {
		t.Errorf("parse called %d times after a row-2 failure, want the pipeline to stop early", got)
	}
}

func TestImportContactsHandlesLargeUpload(t *testing.T) {
	const n = 2000
	lines := make([]string, n)
	want := make([]string, n)
	for i := range lines {
		lines[i] = "user" + strconv.Itoa(i) + "@x"
		want[i] = "row" + strconv.Itoa(i+1) + ":" + lines[i]
	}

	got, err := ImportContacts(context.Background(), lines, parse, insert)
	if err != nil {
		t.Fatalf("ImportContacts() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ImportContacts() returned %d IDs, want %d in file order", len(got), n)
	}
}
