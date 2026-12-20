# Parcel Pack

Group package weights into shipping boxes with a fixed weight limit.

**Go 1.22+** · Standard library · First-fit decreasing

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers two full boxes. To try your own data, send one JSON object to standard input.

```json
{"weights":[4,3,7,6],"capacity":10}
```

The result is written to standard output.

```json
[[7,3],[6,4]]
```

## How it works

Sort positive integer weights from heavy to light. Put each package in the earliest box with sufficient remaining capacity. This heuristic is fast on modest lists and can use extra boxes compared with the optimum.

Read [the implementation](pack.go) and [the test cases](pack_test.go) together. The tests also cover an empty shipment and an overweight item. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Compare this plan with a lower bound based on total weight.
