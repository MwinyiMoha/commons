package cache

type Option func(*options)

type options struct {
	codec  Codec
	prefix string
}

func WithCodec(c Codec) Option {
	return func(o *options) {
		o.codec = c
	}
}

func WithPrefix(p string) Option {
	return func(o *options) {
		o.prefix = p
	}
}

func defaultOptions() options {
	return options{
		codec:  &JSONCodec{},
		prefix: "",
	}
}
