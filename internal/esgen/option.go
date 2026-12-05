package esgen

// Option configures a Generator instance.
type Option func(*defaultGenerator)

// WithParameter sets the protoc-gen-es plugin parameter string.
func WithParameter(parameter string) Option {
	return func(g *defaultGenerator) {
		g.parameter = parameter
	}
}
