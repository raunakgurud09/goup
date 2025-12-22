# ✉️ goup

goup is a CLI that generates likely email permutations for a person at a company, validates them (format, MX, SMTP), and exports results to CSV or JSON. Built with Bubble Tea + Lip Gloss for a pleasant terminal experience.

```
   _____                 _
  / ____|               | |
 | |  __   ___   _   _  | |  ___   _ __    ___
 | | |_ | / _ \ | | | | | | / _ \ | '_ \  / __|
 | |__| || (_) || |_| | | || (_) || | | || (__
  \_____| \___/  \__,_| |_| \___/ |_| |_| \___|
```

## Install & run

Clone the repo, then install the CLI so `goup` is on your PATH:

```bash
go install ./cmd/goup
```

By default Go installs binaries to `$GOPATH/bin` (often `~/go/bin`). Make sure that directory is on your PATH.

Or run directly from the repo without installing:

```bash
go run ./cmd/goup
```

## Quick start

Run the binary with the default interactive flow:

```bash
goup
```

You will be asked for:

- Company domain (e.g., example.com)
- First name
- Last name
- Confirmation of generated permutations
- Whether to export results

### Advanced mode (bulk names)

Select **Advance** in the mode picker to process multiple people for the same domain. Enter first/last names line by line; leave first name blank to finish. The rest of the flow (confirmation, validation, export) remains the same.

## Commands and flags

- `-workers <n>`: number of concurrent validators (default 5). You can also set `GOUP_WORKERS`.
- `-export <path>`: auto-export results to CSV or JSON without prompting (e.g., `results.csv` or `results.json`). Env alternative: `GOUP_EXPORT_PATH`.
- `-export-only-verified`: when exporting, omit rows with `unknown` status.

Examples:

```bash
# Run with 10 workers and auto-export to CSV
goup -workers 10 -export results.csv

# Auto-export JSON, skipping unknowns
goup -export results.json -export-only-verified
```

## Interactive prompts

If no `-export` flag is given, the tool will prompt:

- `Export results? [y/N]:`
- `Enter filename (default results.csv):`

If the chosen file already exists, a timestamp is appended to avoid overwriting.

## Output and formats

- **Summary**: counts of valid/invalid/unknown after validation.
- **CSV**: headers `email,status,confidence,reason,domain,run_at`.
- **JSON**: includes domain, run timestamp, whether unknowns were filtered, and the rows.

## Environment variables

- `GOUP_WORKERS`: override worker count (same behavior as `-workers`).
- `GOUP_EXPORT_PATH`: default export path (used if `-export` flag is not set).

## Tips

- Provide a real domain; validation checks MX and SMTP. Some servers deliberately hide mailbox existence, which will appear as `unknown`.
- Use `-export-only-verified` when you only care about definitive valid/invalid results.
- If you run into network restrictions for SMTP/MX, try fewer workers or run on a network that allows outbound port 25.

## Development

Run tests:

```bash
go test ./...
```

Key packages:

- `internal/generator`: builds email permutations.
- `internal/validator`: format, MX, SMTP checks (streamed with worker pool).
- `internal/ui`: Bubble Tea flows, progress, prompts, exports.
