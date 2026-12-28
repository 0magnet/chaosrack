package radiobrowser

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// The tuner's dial. A broadcast dial is printed with frequencies, so a hand
// can go back to a station by where it is. A station whose name gives its
// frequency, as "WRR 101.1 FM" does, stands at that frequency on an FM or
// AM band. Internet stations have none, so they stand on a NET band in
// order of name, printed with the alphabet.

// Band is a band of the dial.
type Band int

// The bands, in the order they are printed left to right. BandFile holds songs
// and no station (DialSongs).
const (
	BandFM Band = iota
	BandAM
	BandNet
	BandFile
)

func (b Band) String() string {
	switch b {
	case BandFM:
		return "FM"
	case BandAM:
		return "AM"
	case BandFile:
		return "FILE"
	}
	return "NET"
}

// The ends of the FM and AM bands as the dial prints them, in MHz and kHz:
// FM 87.5 to 108 MHz, and AM 530 to 1700 kHz as the US band runs.
const (
	dialFMLow, dialFMHigh = 87.5, 108
	dialAMLow, dialAMHigh = 520, 1720
)

// dialFMFigures and dialAMFigures are the frequencies printed on each band.
var (
	dialFMFigures = []float64{88, 92, 96, 100, 104, 108}
	dialAMFigures = []float64{600, 800, 1000, 1200, 1400, 1600}
)

// An FM frequency is written with its tenth, "101.1", or whole beside FM, as
// "KACV 90 FM" and "FM90" are. An AM one says AM or kHz beside it, or stands
// in a name with a US call sign, as "WBBR 1130" and "1440 KEYS" do.
var (
	dialFMFreq    = regexp.MustCompile(`(?:^|[^0-9.])(8[7-9]|9[0-9]|10[0-7])[.,]([0-9])(?:[^0-9]|$)`)
	dialFMWhole   = regexp.MustCompile(`\bFM\s*(8[89]|9[0-9]|10[0-7])\b|\b(8[89]|9[0-9]|10[0-7])\s*FM\b`)
	dialAMKHz     = `(53[0-9]|5[4-9][0-9]|[6-9][0-9]{2}|1[0-6][0-9]{2}|1700)`
	dialAMMarked  = regexp.MustCompile(`\b` + dialAMKHz + `\s*(?:AM|KHZ)\b`)
	dialAMLeading = regexp.MustCompile(`\bAM\s*` + dialAMKHz + `\b`)
	dialAMBare    = regexp.MustCompile(`(?:^|[^0-9.])` + dialAMKHz + `(?:[^0-9.]|$)`)
	dialCallSign  = regexp.MustCompile(`\b[KW][A-Z]{2,3}\b`)
)

// Frequency is the band and frequency a station's name gives, in MHz on
// FM and kHz on AM, or BandNet and 0 for a name that gives none.
func Frequency(name string) (Band, float64) {
	up := strings.ToUpper(strings.Join(strings.Fields(name), " "))
	if m := dialFMFreq.FindStringSubmatch(up); m != nil {
		f := dialNumber(m[1] + "." + m[2])
		return BandFM, f
	}
	for _, re := range []*regexp.Regexp{dialAMMarked, dialAMLeading} {
		if m := re.FindStringSubmatch(up); m != nil {
			f := dialNumber(m[1])
			return BandAM, f
		}
	}
	if m := dialFMWhole.FindStringSubmatch(up); m != nil {
		f := dialNumber(m[1] + m[2])
		return BandFM, f
	}
	if m := dialAMBare.FindStringSubmatch(up); m != nil && dialCallSign.MatchString(up) {
		f := dialNumber(m[1])
		return BandAM, f
	}
	return BandNet, 0
}

// dialNumber is a frequency the patterns above matched, which are digits.
func dialNumber(s string) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return f
}

// BandOf is the band s stands on.
func BandOf(s Station) Band {
	if s.Track {
		return BandNet
	}
	b, _ := Frequency(s.Name)
	return b
}

// DialBand is the stations of stations that stand on band, in their order.
func DialBand(stations []Station, band Band) []Station {
	var out []Station
	for _, s := range stations {
		if BandOf(s) == band {
			out = append(out, s)
		}
	}
	return out
}

// DialName is s's name as the dial sorts it: folded to upper case, without
// the punctuation and leading "The " that would put ".977 80s" or
// "The Wave" somewhere a reader would not look for it.
func DialName(name string) string {
	f := strings.ToUpper(strings.Join(strings.Fields(name), " "))
	f = strings.TrimLeftFunc(f, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	if rest, ok := strings.CutPrefix(f, "THE "); ok && rest != "" {
		f = rest
	}
	return f
}

// DialLetter is where a name stands on the NET band: its first letter, or
// "#" for one that starts with a digit or anything else.
func DialLetter(name string) string {
	if d := DialName(name); d != "" && d[0] >= 'A' && d[0] <= 'Z' {
		return d[:1]
	}
	return "#"
}

// DialOrder is stations in dial order: FM by frequency, then AM by
// frequency, then NET with "#" first and A to Z by name. Stable, so
// stations that tie keep the directory's order, the most listened to first.
func DialOrder(stations []Station) []Station {
	out := slices.Clone(stations)
	slices.SortStableFunc(out, func(a, b Station) int {
		ba, fa := Frequency(a.Name)
		bb, fb := Frequency(b.Name)
		switch {
		case ba != bb:
			return int(ba) - int(bb)
		case fa < fb:
			return -1
		case fa > fb:
			return 1
		case ba != BandNet:
			return 0
		}
		la, lb := DialLetter(a.Name), DialLetter(b.Name)
		if la != lb {
			if la == "#" {
				return -1
			}
			if lb == "#" {
				return 1
			}
		}
		return strings.Compare(DialName(a.Name), DialName(b.Name))
	})
	return out
}

// DialSpan is the stretch of the dial one band is printed on, as fractions
// of the dial's width.
type DialSpan struct {
	Band     Band
	From, To float64
}

// DialFigure is a frequency or letter printed on the dial, At a fraction of
// its width.
type DialFigure struct {
	Text string
	At   float64
}

// Dial is where everything on the dial stands: each station or song, in the order
// given, the ticks printed for them, the bands that have any, and the figures
// printed over them.
type Dial struct {
	At      []float64
	Ticks   []float64
	Spans   []DialSpan
	Figures []DialFigure
}

// DialLabelGap is the least room, as a fraction of the dial, between two
// figures printed on it.
const DialLabelGap = 0.035

// dialBandShare is the least of the dial a band with stations is given,
// so one FM station among two hundred streams still has a band to stand on.
const dialBandShare = 0.2

// dialBandGap is the blank between two bands.
const dialBandGap = 0.03

// DialLayout places stations, which DialOrder sorted, on the dial. Each band
// with stations is given a share of the width by how many it has, at least
// dialBandShare. A figure closer than gap to the one printed before it is
// left out, as a dial's printing skips a figure where two would touch.
func DialLayout(stations []Station, gap float64) Dial {
	var count [3]int
	bands := make([]Band, len(stations))
	freqs := make([]float64, len(stations))
	for i, s := range stations {
		bands[i], freqs[i] = Frequency(s.Name)
		count[bands[i]]++
	}
	var weight [3]float64
	total, used := 0.0, 0
	for b, c := range count {
		if c > 0 {
			weight[b] = max(float64(c), dialBandShare*float64(len(stations)))
			total += weight[b]
			used++
		}
	}
	d := Dial{At: make([]float64, len(stations))}
	if used == 0 {
		return d
	}
	room := 1 - dialBandGap*float64(used-1)
	from := 0.0
	var spans [3]DialSpan
	for b := range count {
		if count[b] == 0 {
			continue
		}
		w := room * weight[b] / total
		spans[b] = DialSpan{Band: Band(b), From: from, To: from + w}
		d.Spans = append(d.Spans, spans[b])
		from += w + dialBandGap
	}
	along := func(sp DialSpan, f, lo, hi float64) float64 {
		return sp.From + (sp.To-sp.From)*(f-lo)/(hi-lo)
	}
	printFigure := func(text string, at float64) {
		if n := len(d.Figures); n > 0 && at-d.Figures[n-1].At < gap {
			return
		}
		d.Figures = append(d.Figures, DialFigure{Text: text, At: at})
	}
	k, last := 0, ""
	for i, b := range bands {
		sp := spans[b]
		switch b {
		case BandFM:
			d.At[i] = along(sp, freqs[i], dialFMLow, dialFMHigh)
		case BandAM:
			d.At[i] = along(sp, freqs[i], dialAMLow, dialAMHigh)
		default:
			d.At[i] = sp.From + (sp.To-sp.From)*(float64(k)+0.5)/float64(count[BandNet])
			k++
		}
	}
	for _, sp := range d.Spans {
		switch sp.Band {
		case BandFM:
			for _, f := range dialFMFigures {
				printFigure(strconv.FormatFloat(f, 'f', -1, 64), along(sp, f, dialFMLow, dialFMHigh))
			}
		case BandAM:
			for _, f := range dialAMFigures {
				printFigure(strconv.FormatFloat(f, 'f', -1, 64), along(sp, f, dialAMLow, dialAMHigh))
			}
		default:
			for i, s := range stations {
				if bands[i] != BandNet {
					continue
				}
				if l := DialLetter(s.Name); l != last {
					printFigure(l, d.At[i])
					last = l
				}
			}
		}
	}
	d.Ticks = d.At
	return d
}

// DialNearest is the station whose place on the dial is nearest at, or -1
// for a dial with none.
func DialNearest(places []float64, at float64) int {
	best, dist := -1, 0.0
	for i, p := range places {
		if e := math.Abs(p - at); best < 0 || e < dist {
			best, dist = i, e
		}
	}
	return best
}

// ShortName is name as a display of n characters shows it. A name that fits
// is kept. One that does not becomes code, where there is one, as a
// country's ISO code; otherwise every word but the last shrinks to its
// initial ("North Carolina" is "N Carolina"), and what is left is cut.
func ShortName(name, code string, n int) string {
	name = strings.Join(strings.Fields(name), " ")
	if len([]rune(name)) <= n {
		return name
	}
	if code != "" {
		return code
	}
	words := strings.Fields(name)
	for i := range len(words) - 1 {
		words[i] = string([]rune(words[i])[:1])
	}
	short := []rune(strings.Join(words, " "))
	return string(short[:min(n, len(short))])
}
