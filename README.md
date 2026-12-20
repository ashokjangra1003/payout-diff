# Payout Diff

Compare two CSV exports and find missing payouts, unexpected orders and net amount differences by currency.

**Go 1.22+** · Standard library · CSV streaming · exact integer arithmetic · joins

A customer paid 15,000 minor units and received a 2,500 refund. The provider sent a single line for 12,500. Those amounts match even though the row counts differ.

## Run the example

```sh
go run . orders.csv settled.csv
go test ./...
```

The two example exports are synthetic. [The report](expected.csv) includes all four outcomes.

| Order | Expected | Received | Difference | Status |
| --- | ---: | ---: | ---: | --- |
| A1 · THB | 12500 | 12500 | 0 | match |
| B2 · USD | 1000 | 900 | -100 | difference |
| C3 · THB | 0 | 300 | 300 | unexpected |
| D4 · THB | 90 | 0 | -90 | missing |

## Bring your own exports

Use the header `event,order,currency,minor` in both files. Each event ID must be unique within its file. Enter refunds as negative integers. Supply currency as three uppercase letters. Decide which fees to include before comparing exports.

[The ledger](ledger.go) reads records sequentially, totals by order and currency, then sorts the union of keys. A missing row differs from a reported zero. Arbitrary-precision integers preserve large totals. Memory grows with distinct events and order/currency pairs. The program writes CSV only after both inputs pass validation.

## Limits

This tool compares exports that already use the same units and order IDs. It does no exchange-rate or fee calculations. Treat output identifiers as text when importing into a spreadsheet. A useful extension would match partial settlements across multiple payout dates.
