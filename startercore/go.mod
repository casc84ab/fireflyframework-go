module github.com/fireflyframework/fireflyframework-go/startercore

go 1.25

require (
	github.com/fireflyframework/fireflyframework-go/actuator v0.0.0-00010101000000-000000000000
	github.com/fireflyframework/fireflyframework-go/cache v0.0.0-00010101000000-000000000000
	github.com/fireflyframework/fireflyframework-go/cqrs v0.0.0-00010101000000-000000000000
	github.com/fireflyframework/fireflyframework-go/eda v0.0.0-00010101000000-000000000000
	github.com/fireflyframework/fireflyframework-go/kernel v0.0.0-00010101000000-000000000000
	github.com/fireflyframework/fireflyframework-go/lifecycle v0.0.0-00010101000000-000000000000
	github.com/fireflyframework/fireflyframework-go/observability v0.0.0-00010101000000-000000000000
	github.com/fireflyframework/fireflyframework-go/scheduling v0.0.0-00010101000000-000000000000
	github.com/fireflyframework/fireflyframework-go/web v0.0.0-00010101000000-000000000000
)

replace github.com/fireflyframework/fireflyframework-go/actuator => ../actuator

replace github.com/fireflyframework/fireflyframework-go/cache => ../cache

replace github.com/fireflyframework/fireflyframework-go/cqrs => ../cqrs

replace github.com/fireflyframework/fireflyframework-go/eda => ../eda

replace github.com/fireflyframework/fireflyframework-go/kernel => ../kernel

replace github.com/fireflyframework/fireflyframework-go/lifecycle => ../lifecycle

replace github.com/fireflyframework/fireflyframework-go/observability => ../observability

replace github.com/fireflyframework/fireflyframework-go/scheduling => ../scheduling

replace github.com/fireflyframework/fireflyframework-go/web => ../web
