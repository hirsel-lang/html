// The Go side of each case. usage: bench CASE ROUNDS
package main

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

const rows = 10000

func report(name string, rounds int, ns int64, page []byte) {
	var check uint64
	for _, b := range page {
		check = check*31 + uint64(b)
	}
	fmt.Printf("{\"case\":%q,\"rounds\":%d,\"ns\":%d,\"got\":\"%d\",\"check\":\"%d\"}\n", name, rounds, ns, len(page), check)
}

func table(names []string) g.Node {
	return h.Table(h.Class("tickets"), g.Map(names, func(name string) g.Node {
		return h.Tr(h.Class("row"),
			h.Td(h.Class(name), g.Text(name)),
			h.Td(g.Text("open & waiting < 3 days")))
	}))
}

func paragraphs(texts []string) g.Node {
	return g.Map(texts, func(text string) g.Node { return h.P(g.Text(text)) })
}

func main() {
	name := os.Args[1]
	rounds, err := strconv.Atoi(os.Args[2])
	if err != nil {
		panic(err)
	}
	names := make([]string, rows)
	texts := make([]string, rows)
	for i := range names {
		names[i] = fmt.Sprintf("ticket-%d", i)
		texts[i] = strings.Repeat(fmt.Sprintf("Plain words of an ordinary paragraph number %d, with R&D in it. ", i), 8)
	}
	var page bytes.Buffer
	start := time.Now()
	for i := 0; i < rounds; i++ {
		page = bytes.Buffer{}
		node := paragraphs
		input := texts
		if name == "table" {
			node, input = table, names
		}
		if err := node(input).Render(&page); err != nil {
			panic(err)
		}
	}
	report(name, rounds, time.Since(start).Nanoseconds(), page.Bytes())
}
