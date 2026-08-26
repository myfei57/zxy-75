package temp

func (t *Temp) CurvePower(elapsed int) int {
	if t.curve == nil {
		return 20
	}
	current, ok := t.curve.AnnealAt(elapsed)
	if !ok {
		return 20
	}
	return t.curve.PowerFor(t.curve.EndTemp(), current)
}
