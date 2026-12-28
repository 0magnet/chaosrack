package rackcatalog

import (
	"bytes"
	"encoding/json"
	"io"
	"reflect"
	"testing"

	"github.com/andybalholm/brotli"

	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// encodeWhole writes c as it was before the pool, every bank whole.
func encodeWhole(t testing.TB, c *Catalog) []byte {
	t.Helper()
	var b bytes.Buffer
	z := brotli.NewWriterOptions(&b, brotli.WriterOptions{Quality: 9, LGWin: 24})
	if err := json.NewEncoder(z).Encode(c); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func encodePooled(t testing.TB, c *Catalog) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := c.Encode(&b); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// TestTheBanksComeBackWhole reads the embedded catalog back from both forms.
func TestTheBanksComeBackWhole(t *testing.T) {
	want, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for name, file := range map[string][]byte{"whole": encodeWhole(t, want), "pooled": encodePooled(t, want)} {
		got, err := Decode(bytes.NewReader(file))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: the catalog read back is another one", name)
		}
		raw, err := io.Copy(io.Discard, brotli.NewReader(bytes.NewReader(file)))
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: %d bytes, %d unpacked", name, len(file), raw)
	}
}

// TestModelsShareTheirBanksItems holds the memory of a rack with many models
// down: an item two banks have alike is one item.
func TestModelsShareTheirBanksItems(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c, err = Decode(bytes.NewReader(encodePooled(t, c))); err != nil {
		t.Fatal(err)
	}
	all, different := 0, map[*rackpic.Item]bool{}
	for _, b := range c.Banks {
		for _, it := range b.Items {
			all++
			different[it] = true
		}
	}
	if len(different)*4 > all {
		t.Errorf("%d items in memory for the %d the banks hold", len(different), all)
	}
}

// TestABankOutsideThePoolIsRefused is a file cut or edited wrong.
func TestABankOutsideThePoolIsRefused(t *testing.T) {
	file := &catalogFile{PooledBanks: map[string]*pooledBank{"lorenz": {Items: []int{3}}}}
	if _, err := banksUnpool(file); err == nil {
		t.Error("an item that is not there was read")
	}
	file = &catalogFile{PooledBanks: map[string]*pooledBank{"lorenz": {Manual: map[int][]int{1: {0}}}}}
	if _, err := banksUnpool(file); err == nil {
		t.Error("a page that is not there was read")
	}
}

// BenchmarkDecode is what a native rack waits for as it starts.
func BenchmarkDecode(b *testing.B) {
	c, err := Load()
	if err != nil {
		b.Fatal(err)
	}
	for name, file := range map[string][]byte{"whole": encodeWhole(b, c), "pooled": encodePooled(b, c)} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := Decode(bytes.NewReader(file)); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
