module github.com/fireflyframework/fireflyframework-go/samples/orders

go 1.25

require (
	github.com/fireflyframework/fireflyframework-go/client v0.0.0-00010101000000-000000000000
	github.com/fireflyframework/fireflyframework-go/cqrs v0.0.0-00010101000000-000000000000
	github.com/fireflyframework/fireflyframework-go/kernel v0.0.0-00010101000000-000000000000
	github.com/fireflyframework/fireflyframework-go/startercore v0.0.0-00010101000000-000000000000
	github.com/fireflyframework/fireflyframework-go/web v0.0.0-00010101000000-000000000000
)

replace github.com/fireflyframework/fireflyframework-go/client => ../../client
replace github.com/fireflyframework/fireflyframework-go/cqrs => ../../cqrs
replace github.com/fireflyframework/fireflyframework-go/kernel => ../../kernel
replace github.com/fireflyframework/fireflyframework-go/startercore => ../../startercore
replace github.com/fireflyframework/fireflyframework-go/web => ../../web
