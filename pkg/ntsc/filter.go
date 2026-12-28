package ntsc

import "math"

// channelReach is how many samples to each side the channel's filter takes in.
const channelReach = 11

// lowpass is a sinc under a raised cosine, reach samples to each side: its middle
// first and then the ones to a side. It is half at cutoff MHz.
func lowpass(cutoff float64, reach int) []float64 {
	out := make([]float64, reach+1)
	sum := 0.
	for i := range out {
		x := 2 * cutoff / samplesMicro * float64(i)
		h := 1 + math.Cos(math.Pi*float64(i)/float64(reach+1))
		if i > 0 {
			h *= math.Sin(math.Pi*x) / (math.Pi * x)
			sum += h
		}
		out[i] = h
		sum += h
	}
	for i := range out {
		out[i] /= sum
	}
	return out
}

// channelTaps passes what is under cutoff, and falls to half 0.7 MHz over it.
func channelTaps(cutoff float64) []float64 { return lowpass(cutoff+0.7, channelReach) }

// noiseKept is what is left of the RMS of a noise that is evened out over three samples,
// as a tuner's own filter leaves it: a grain of snow is as wide as a channel lets it be.
var noiseKept = math.Sqrt(6) / 4

// colorReach and colorTaps are the filter of the color before it is sent: 1.7 dB down
// at 1.3 MHz and 25 dB at 3.6, for clause 7.2's less than 2 and at least 20.
const colorReach = 5

var colorTaps = [colorReach + 1]float32(floats(lowpass(2.2, colorReach)))

func floats(x []float64) []float32 {
	out := make([]float32, len(x))
	for i, v := range x {
		out[i] = float32(v)
	}
	return out
}

// decodeReach and decodeTaps are the receiver's color filter, half at 0.6 MHz as a
// home receiver's is. It is a raised cosine of 24 samples, which has nothing left of
// the subcarrier or of twice that.
const decodeReach = 11

var decodeTaps = func() (out [decodeReach + 1]float32) {
	for i := range out {
		out[i] = float32((1 + math.Cos(math.Pi*float64(i)/(decodeReach+1))) / (2 * (decodeReach + 1)))
	}
	return out
}()

// decodeSine and decodeCosine are decodeTaps on the subcarrier, for a place where it is
// at the start of a cycle: from decodeReach samples before it to as many after.
var decodeSine, decodeCosine = func() (sin, cos [2*decodeReach + 1]float32) {
	for i := range sin {
		k := i - decodeReach
		h := 2 * decodeTaps[max(k, -k)]
		sin[i], cos[i] = h*quarter[k&3], h*quarter[(k+1)&3]
	}
	return sin, cos
}()
