package dynamics

// holdRefusals are the flows with no loop to hold, and why, as their HOLD's
// tooltip says it. The first three were followed for 12,000 turns and none of
// the 200 nearest returns of each length closed (TestLoopSeeds finds the
// rest's in 1,600).
var holdRefusals = map[string]string{
	"bouali":      "this flow crawls, then dashes. In the dash it is thrown off its loops harder than a small nudge can pull",
	"dequanli":    "no path that closes on itself was found in this flow, up to twelve turns long",
	"sprott":      "no path that closes on itself was found in this flow, up to twelve turns long",
	"threescroll": "no path that closes on itself was found in this flow, up to twelve turns long",
}
