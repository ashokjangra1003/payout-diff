package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math/big"
	"slices"
	"sort"
	"strings"
)

type key struct{ order, currency string }

type ledger map[key]*big.Int

// Each export owns its event IDs. Orders can have multiple captures and refunds.
func readLedger(r io.Reader) (ledger, error) {
	cr := csv.NewReader(r)
	header, err := cr.Read()
	if err != nil {
		return nil, err
	}
	if !slices.Equal(header, []string{"event", "order", "currency", "minor"}) {
		return nil, fmt.Errorf("expected event,order,currency,minor")
	}
	totals := ledger{}
	seen := map[string]bool{}
	for line := 2; ; line++ {
		row, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return totals, nil
		}
		if err != nil {
			return nil, err
		}
		for i, v := range row {
			row[i] = strings.TrimSpace(v)
		}
		event, order, unit := row[0], row[1], row[2]
		if seen[event] || event == "" || order == "" {
			return nil, fmt.Errorf("record %d: repeated event or blank identifier", line)
		}
		seen[event] = true
		if len(unit) != 3 || strings.Trim(unit, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
			return nil, fmt.Errorf("record %d: use three uppercase currency letters", line)
		}
		amount, ok := new(big.Int).SetString(row[3], 10)
		if !ok {
			return nil, fmt.Errorf("record %d: amount must use integer minor units", line)
		}
		k := key{order, unit}
		if totals[k] == nil {
			totals[k] = new(big.Int)
		}
		totals[k].Add(totals[k], amount)
	}
}

func compare(orders, settled io.Reader, out io.Writer) error {
	a, err := readLedger(orders)
	if err != nil {
		return fmt.Errorf("orders: %w", err)
	}
	b, err := readLedger(settled)
	if err != nil {
		return fmt.Errorf("settlements: %w", err)
	}
	keys := make([]key, 0, len(a)+len(b))
	for k := range a {
		keys = append(keys, k)
	}
	for k := range b {
		if a[k] == nil {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].order == keys[j].order {
			return keys[i].currency < keys[j].currency
		}
		return keys[i].order < keys[j].order
	})
	w := csv.NewWriter(out)
	if err := w.Write([]string{"order", "currency", "expected", "actual", "delta", "status"}); err != nil {
		return err
	}
	for _, k := range keys {
		expected, actual := a[k], b[k]
		status := "match"
		switch {
		case expected == nil:
			expected = new(big.Int)
			status = "unexpected"
		case actual == nil:
			actual = new(big.Int)
			status = "missing"
		case expected.Cmp(actual) != 0:
			status = "difference"
		}
		delta := new(big.Int).Sub(actual, expected)
		if err := w.Write([]string{k.order, k.currency, expected.String(), actual.String(), delta.String(), status}); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}
