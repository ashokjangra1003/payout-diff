package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestExample(t *testing.T) {
	var buf bytes.Buffer
	if err := run([]string{"orders.csv", "settled.csv"}, &buf); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("expected.csv")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Fatal(buf.String())
	}
}

const header = "event,order,currency,minor\n"

func TestInvalidRecord(t *testing.T) {
	for _, bad := range []string{"a,O,THB,5\na,O,THB,6", "a,O,THB,0.1", "a,O,thb,1", "a,O", "a,,USD,7"} {
		var buf bytes.Buffer
		if err := compare(strings.NewReader(header+bad), strings.NewReader(header), &buf); err == nil || buf.Len() != 0 {
			t.Fatal(bad)
		}
	}
}

func TestZeroAndLarge(t *testing.T) {
	var buf bytes.Buffer
	err := compare(strings.NewReader(header+"a,O,THB,0"), strings.NewReader(header+"b,O,USD,99999999999999999999\nc,O,USD,1"), &buf)
	if err != nil || !strings.Contains(buf.String(), "0,0,0,missing") || !strings.Contains(buf.String(), "100000000000000000000,unexpected") {
		t.Fatal(err, buf.String())
	}
}
