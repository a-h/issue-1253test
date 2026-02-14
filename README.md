# issue-1253

## Creation steps

- Set up project

```bash
go mod init issue-1253test
go get github.com/a-h/templ
go get github.com/indaco/goaster
```

- Create `main.go` source file.

- Run project in watch mode, and access http://localhost:1253 in the browser.

- Note the error.

```bash
templ generate --watch -cmd="go run ."
(✓) Watching files
(✓) Watched file updated [ file=/Users/adrian/github.com/a-h/issue-1253test/main.go ]
(✓) Post-generation event received, processing... [ needsRestart=true needsBrowserReload=true ]
(✓) Executing command [ command=go run . ]
2026/02/14 11:09:28 failed to render component: templ: failed to get watched strings for "/Users/adrian/go/pkg/mod/github.com/indaco/goaster@v0.2.3/components/css/colors_templ.go": templ: failed to open /var/folders/41/f9l_y7sd0y99gnh9dt2z8sd80000gn/T/templ_b05a706d7609be07cdb8c528baebe51e964971048977aadc3ca50e9bc84e902c.txt: open /var/folders/41/f9l_y7sd0y99gnh9dt2z8sd80000gn/T/templ_b05a706d7609be07cdb8c528baebe51e964971048977aadc3ca50e9bc84e902c.txt: no such file or directory
```
