package dynamics

// holdRefusals are the flows with no loop to hold, and why, as their HOLD's
// tooltip says it. The Dequan Li, Sprott and Three-Scroll were followed for 12,000 turns and none of
// the 200 nearest returns of each length closed (TestLoopSeeds finds the
// rest's in 1,600).
var holdRefusals = map[string]string{
	"strizhak":          "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"wangwings":         "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"bouali":            "this flow crawls, then dashes. In the dash it is thrown off its loops harder than a small nudge can pull",
	"gissinger":         "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"henonheiles":       "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"laserfeedback":     "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"hj4":               "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"le9":               "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"ne8":               "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"se13":              "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"se16":              "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"se19":              "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"sl12":              "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"zhouchen":          "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"yuwang2":           "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"vb24":              "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"circlerest":        "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"squarerest":        "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"diodejerk":         "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"cellneural":        "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"tumor":             "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"hyperjerk12":       "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"hypergao2":         "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"hyperwan":          "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"quadrupole":        "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"neuronsadapting":   "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"se15":              "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"qiuxujiang":        "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"sprottjafari":      "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"vaidyanathanvolos": "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"deng":              "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"zhangliao":         "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"kountchou":         "no loop was found in this flow, up to twelve turns long, that a small nudge can hold it on",
	"dequanli":          "no path that closes on itself was found in this flow, up to twelve turns long",
	"sprott":            "no path that closes on itself was found in this flow, up to twelve turns long",
	"threescroll":       "no path that closes on itself was found in this flow, up to twelve turns long",
}
