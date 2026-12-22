# Speed against gomponents

`workload.json` is a `hirsel-perf` workload. It builds two pages with this package and with
[gomponents](https://github.com/maragudk/gomponents) 1.1.0, and needs Go 1.27. A row counts
only if both report the same page length and hash.

| Row | Page |
| --- | --- |
| `html-table` | A table of 10,000 rows with a class and escaped text |
| `html-text` | 10,000 paragraphs of about 500 bytes with an `&` in each sentence |

gomponents builds a tree of nodes and then renders it, while this package writes the page
as it goes. Every program is pinned to one core, so Go's garbage collector shares that core.

With the `hirsel-perf` bundle, on an idle Linux machine:

```sh
./run --prepare --workload PATH/bench --rows html
./run --measure --workload PATH/bench --rows html
```

`hirsel/` depends on a published revision of this package, not on the files beside it. To
measure another one, run `hirsel add "git+https://github.com/hirsel-lang/html#REV"` in a
copy of `hirsel/` outside this repository, and copy `hirsel.hdata` and `hirsel.lock` back.
