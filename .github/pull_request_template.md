## What changed

## How tested

- [ ] `go test ./parser/... -v` passes
- [ ] Edge cases considered: named events, multi-line data, lines over 64 KB, cancellation

## Checklist

- [ ] No event can be silently lost without documentation
- [ ] Limitations stay honest in README
