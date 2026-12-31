# pony 

A small command-line tool that checks if your websites are up.
It checks them all at the same time and shows the results in color.

```
╭──────────────────────────────────────────────────────────╮
│ ● https://google.com             200 OK          541ms   │
│ ● https://github.com/not-real    404 Not Found   459ms   │
│ ● https://nope-12345.com         down                    │
╰──────────────────────────────────────────────────────────╯
```

## Install

Needs Go 1.25 or newer.

```bash
go install github.com/miraskbk/pony@latest
```

## Use

```bash
pony https://google.com https://github.com
```

| Color | Meaning |
|---|---|
| 🟢 Green | the site is up |
| 🟡 Yellow | it answered with an error (400 or higher) |
| 🔴 Red | no answer or it took longer than 10 seconds |

