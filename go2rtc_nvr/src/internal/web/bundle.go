package web

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// The modules of the page are joined into one script, as a phone spends more time
// on sixty small files than on what is in them. No tool is needed for that,
// because all of them are written the same way, which TestBundle checks: imports
// are named and come from the same folder, exports stand before a const, a
// function or a class, and no module needs itself through others.
var (
	importLine = regexp.MustCompile(`(?m)^import (?:(?:\{([^}]*)\}|\* as (\w+)) from )?'\./([\w-]+)\.js';`)
	exportLine = regexp.MustCompile(`(?m)^export ((?:async )?(?:const|function|class)\*? ([\w$]+))`)
	waits      = regexp.MustCompile(`(?m)^(?:\S.*)?\bawait\b`) // maybe outside of any function
	renamed    = regexp.MustCompile(` as `)
)

// bundle joins a module of static/js with everything it imports. Each becomes a
// function that returns its exports, in the order in which a browser would run
// them.
func bundle(first string, files map[string][]byte) []byte {
	var out bytes.Buffer
	done := make(map[string]bool)
	var add func(file string)
	add = func(file string) {
		if done[file] {
			return
		}
		done[file] = true
		source := files["js/"+file]
		for _, m := range importLine.FindAllSubmatch(source, -1) {
			add(string(m[3]) + ".js")
		}
		body := importLine.ReplaceAllFunc(source, func(line []byte) []byte {
			m := importLine.FindSubmatch(line)
			switch from := variable(string(m[3])); {
			case m[1] != nil:
				return fmt.Appendf(nil, "const {%s} = %s;", renamed.ReplaceAll(m[1], []byte(": ")), from)
			case m[2] != nil:
				return fmt.Appendf(nil, "const %s = %s;", m[2], from)
			}
			return nil
		})
		var exports []string
		for _, m := range exportLine.FindAllSubmatch(body, -1) {
			exports = append(exports, string(m[2]))
		}
		slices.Sort(exports)
		body = exportLine.ReplaceAll(body, []byte("$1"))
		begin := "("
		if waits.Match(body) {
			begin = "await (async "
		}
		fmt.Fprintf(&out, "// %s\nconst %s = %s() => {\n%s\nreturn { %s };\n})();\n", file, variable(strings.TrimSuffix(file, ".js")), begin, body, strings.Join(exports, ", "))
	}
	add(first)
	return out.Bytes()
}

func variable(module string) string { return "$$" + strings.ReplaceAll(module, "-", "_") }
