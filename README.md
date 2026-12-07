# go-basics

Small Go programs from the course labs.

## Setup

```bash
git clone https://github.com/bhagyanshgarg/go-basics.git && cd go-basics
go vet ./...
go test ./...
go run ./cmd/wordfreq <file.txt>
go run ./cmd/slicetrap
```

## Note: the shared-backing-array trap

A slice is a window onto an array, not a copy. Changing the slice changes the array:

```go
arr := [5]int{1, 2, 3, 4, 5}
s := arr[1:4]
s[0] = 99
fmt.Println(arr, s)
```

Output (the original array was modified):

```
arr: [1 99 3 4 5]
s:   [99 3 4]
```

Fix: `copy` into a new slice so it has its own backing array:

```go
c := make([]int, 3)
copy(c, arr[1:4])
c[0] = 99
```

Output (the array is untouched):

```
arr: [1 2 3 4 5]
c:   [99 3 4]
```

Run `go run ./cmd/slicetrap` to see both.
