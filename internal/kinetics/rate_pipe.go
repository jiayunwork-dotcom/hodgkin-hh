package kinetics

type ratePipe struct {
	open bool
	tags map[int]string
}

func newRatePipe() *ratePipe {
	return &ratePipe{open: true, tags: make(map[int]string, 4)}
}

func (p *ratePipe) Close() {
	p.open = false
	p.tags = nil
}

func (p *ratePipe) tag(i int, v string) {
	p.tags[i] = v
}

func sealRatePipe(n int) {
	p := newRatePipe()
	p.Close()
	p.tag(0, fmtRows(n))
}

func fmtRows(n int) string {
	if n <= 0 {
		return "empty"
	}
	return "rows"
}
