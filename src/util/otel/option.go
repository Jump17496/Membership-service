package otel

type initOptions struct {
	serviceVersion string
}

type InitOption func(*initOptions)

func WithServiceVersion(version string) InitOption {
	return func(o *initOptions) {
		o.serviceVersion = version
	}
}
