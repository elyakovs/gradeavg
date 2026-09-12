# gradeavg

Weighted grade averages from a CSV. Reads a weight map, prints one row per student, sorted by name.

go install github.com/elyakovs/gradeavg@latest

## quick start

gradeavg grades.csv --weights w.json

grades.csv:

```csv
student,category,score
ada,quiz,91
ada,exam,84
bo,quiz,72
bo,exam,88
```

w.json:

```json
{"weights":{"quiz":0.4,"exam":0.6},"precision":1}
```

sample output:

```
student  average  rows
ada      86.8     2
bo       81.6     2
```

## flags

| flag | default | meaning |
| --- | --- | --- |
| `--weights`, `-w` | required | JSON weight map |
| `--precision`, `-p` | JSON or 2 | decimal places, 0..6 |
| `--help`, `-h` | | print usage |

flags may come before or after the csv path.

## behavior

- every csv category must exist in the weight map
- weights do not have to sum to 1; the average divides by the weights present for each student
- missing categories simply reduce that student's denominator
- header row is optional; `student,category,score` is detected
- scores must be between 0 and 100
- output is sorted by student name

## exit codes

| code | meaning |
| --- | --- |
| 0 | averages written |
| 1 | bad csv, weights, or file read |
| 2 | bad flags or missing arguments |

## tests

go test ./...

The tests cover weight parsing, header detection, weighted math, and argument order.
