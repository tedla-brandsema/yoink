# Page titles

Join the words in a title with hyphens.

```go
func Slug(title string) string {
	return strings.Join(strings.Fields(title), "-")
}
```
