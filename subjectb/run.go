package subjectb

import (
	"fmt"
	"math"
	"math/rand/v2"
	"regexp"
	"strconv"
	"strings"

	"github.com/jim-ww/itpec-sensei/examdata"
	"github.com/jim-ww/itpec-sensei/pseudo"
)

// Limits for one checker run: distractors often loop forever or recurse
// without end, which must fail fast instead of running for seconds.
const (
	maxSteps = 200_000
	maxDepth = 500
)

// result is what one call did.
type result struct {
	Output  string // printed lines, joined with \n
	Value   string // pseudo.Format of the returned value, "" if none
	Err     string // parse or runtime error
	Globals map[string]string
	Lines   int // lines matching the counted pattern that ran
}

// runOpts are the interpreter options a question asks for.
func runOpts(t *examdata.Text) pseudo.Options {
	o := pseudo.Options{ZeroBased: t.ZeroBased(), RealDivision: t.RealDivision, MaxSteps: maxSteps, MaxDepth: maxDepth}
	if t.Verify != nil && t.Verify.Random != nil {
		o.Seed = t.Verify.Random.Seed
	}
	return o
}

// run parses src, runs its top level, then evaluates call (if any) on a
// fresh interpreter. globals are formatted afterwards; lines containing
// count (if not empty) are counted.
func run(src string, opts pseudo.Options, call string, globals []string, count string) result {
	prog, err := pseudo.Parse(src)
	if err != nil {
		return result{Err: "does not parse: " + err.Error()}
	}
	var out strings.Builder
	opts.Output = &out
	var res result
	if count != "" {
		opts.Tracer = pseudo.TracerFunc(func(ev pseudo.Event) {
			if ev.Kind == pseudo.EventLine && strings.Contains(ev.Source, count) {
				res.Lines++
			}
		})
	}
	in := pseudo.New(prog, opts)
	err = in.Run()
	if err == nil && call != "" {
		var v pseudo.Value
		v, err = in.Eval(call)
		if err == nil && v != nil {
			res.Value = pseudo.Format(v)
		}
	}
	if err != nil {
		res.Err = err.Error()
	}
	res.Output = strings.TrimRight(out.String(), "\n")
	if len(globals) > 0 {
		res.Globals = map[string]string{}
		for _, g := range globals {
			v, _ := in.Global(g)
			res.Globals[g] = pseudo.Format(v)
		}
	}
	return res
}

var numberRe = regexp.MustCompile(`-?\d+(\.\d+)?([eE][-+]?\d+)?`)

// sameText compares two printed values or outputs, allowing numbers to
// differ by rounding noise (a reference using another algorithm may end
// in ...0000001).
func sameText(a, b string) bool {
	if a == b {
		return true
	}
	na, nb := numberRe.FindAllStringIndex(a, -1), numberRe.FindAllStringIndex(b, -1)
	if len(na) != len(nb) || len(na) == 0 {
		return false
	}
	if numberRe.ReplaceAllString(a, "#") != numberRe.ReplaceAllString(b, "#") {
		return false
	}
	for i := range na {
		x, err1 := strconv.ParseFloat(a[na[i][0]:na[i][1]], 64)
		y, err2 := strconv.ParseFloat(b[nb[i][0]:nb[i][1]], 64)
		if err1 != nil || err2 != nil {
			return false
		}
		if math.Abs(x-y) > 1e-9*math.Max(1, math.Max(math.Abs(x), math.Abs(y))) {
			return false
		}
	}
	return true
}

var (
	randIntRe    = regexp.MustCompile(`randint\(\s*(-?\d+)\s*,\s*(-?\d+)\s*\)`)
	randArrayRe  = regexp.MustCompile(`randarray\(\s*(\d+)\s*,\s*(-?\d+)\s*,\s*(-?\d+)\s*\)`)
	randStringRe = regexp.MustCompile(`randstring\(\s*(\d+)\s*,\s*"([^"]*)"\s*\)`)
)

// randomCalls expands r into r.Cases concrete calls.
func randomCalls(r *examdata.Random) ([]string, error) {
	rng := rand.New(rand.NewPCG(r.Seed, 1))
	between := func(lo, hi string) int64 {
		l, _ := strconv.ParseInt(lo, 10, 64)
		h, _ := strconv.ParseInt(hi, 10, 64)
		if h < l {
			return l
		}
		return l + rng.Int64N(h-l+1)
	}
	calls := make([]string, 0, r.Cases)
	for range r.Cases {
		c := randIntRe.ReplaceAllStringFunc(r.Call, func(m string) string {
			s := randIntRe.FindStringSubmatch(m)
			return strconv.FormatInt(between(s[1], s[2]), 10)
		})
		c = randArrayRe.ReplaceAllStringFunc(c, func(m string) string {
			s := randArrayRe.FindStringSubmatch(m)
			n, _ := strconv.Atoi(s[1])
			elems := make([]string, n)
			for i := range elems {
				elems[i] = strconv.FormatInt(between(s[2], s[3]), 10)
			}
			return "{" + strings.Join(elems, ", ") + "}"
		})
		c = randStringRe.ReplaceAllStringFunc(c, func(m string) string {
			s := randStringRe.FindStringSubmatch(m)
			n, _ := strconv.Atoi(s[1])
			alphabet := []rune(s[2])
			if len(alphabet) == 0 {
				return `""`
			}
			var sb strings.Builder
			for range n {
				sb.WriteRune(alphabet[rng.IntN(len(alphabet))])
			}
			return strconv.Quote(sb.String())
		})
		if strings.Contains(c, "randint(") || strings.Contains(c, "randarray(") || strings.Contains(c, "randstring(") {
			return nil, fmt.Errorf("random call %q: randint/randarray/randstring take literal arguments", r.Call)
		}
		calls = append(calls, c)
	}
	return calls, nil
}

// derive computes the value of a description blank by running d.Call on src.
func derive(src string, opts pseudo.Options, d examdata.Derive) (string, error) {
	res := run(src, opts, d.Call, nil, "")
	if res.Err != "" {
		return "", fmt.Errorf("%s: %s", d.Call, res.Err)
	}
	var v string
	switch d.Take {
	case "output":
		join := d.Join
		if join == "" {
			join = ", "
		}
		v = strings.Join(strings.Split(res.Output, "\n"), join)
	case "return":
		v = res.Value
	case "count":
		n := 0
		for _, l := range strings.Split(res.Output, "\n") {
			if l == d.Match {
				n++
			}
		}
		v = strconv.Itoa(n)
	default:
		return "", fmt.Errorf("derive %s: take must be output, return or count, not %q", d.Blank, d.Take)
	}
	if d.Round != nil {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return "", fmt.Errorf("derive %s: round needs a number, got %s", d.Blank, v)
		}
		v = strconv.FormatFloat(f, 'f', *d.Round, 64)
	}
	return v, nil
}

// sameValue compares an option's fill with a derived value, ignoring
// spacing and quote style.
func sameValue(fill, derived string) bool {
	clean := strings.NewReplacer(" ", "", " ", "", `"`, "", "“", "", "”", "", "'", "").Replace
	return sameText(clean(fill), clean(derived))
}
