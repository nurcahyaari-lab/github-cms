Good writing is easy to scan. Short paragraphs, clear headings and real code help readers
learn fast. Here is [a link](#) and some `inline code`.

## Handling errors

Wrap errors with context, so the log tells you **where** something failed:

```go
func readConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %s: %w", path, err) // keep the cause
	}
	var c Config
	return c, json.Unmarshal(data, &c)
}
```

> Errors are values. Treat them like any other value.

### Checklist

- Return errors, don't panic
- Add context with `%w`
- Check them with `errors.Is`
