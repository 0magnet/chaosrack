package uitool

import "errors"

// renderRackPortrait runs the native rack, which a page cannot.
func renderRackPortrait(string, string, *rackPortrait) error { return errors.New("runs on a host") }

func portraitFilesFault(string, float64) error { return nil }
