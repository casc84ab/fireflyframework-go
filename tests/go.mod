module github.com/fireflyframework/fireflyframework-go/tests

go 1.25

require (
	github.com/fireflyframework/fireflyframework-go/callbacks v0.0.0-00010101000000-000000000000
	github.com/fireflyframework/fireflyframework-go/cqrs v0.0.0-00010101000000-000000000000
	github.com/fireflyframework/fireflyframework-go/kernel v0.0.0-00010101000000-000000000000
	github.com/fireflyframework/fireflyframework-go/observability v0.0.0-00010101000000-000000000000
	github.com/fireflyframework/fireflyframework-go/orchestration v0.0.0-00010101000000-000000000000
	github.com/fireflyframework/fireflyframework-go/startercore v0.0.0-00010101000000-000000000000
	github.com/fireflyframework/fireflyframework-go/webhooks v0.0.0-00010101000000-000000000000
)

replace github.com/fireflyframework/fireflyframework-go/callbacks => ../callbacks
replace github.com/fireflyframework/fireflyframework-go/cqrs => ../cqrs
replace github.com/fireflyframework/fireflyframework-go/kernel => ../kernel
replace github.com/fireflyframework/fireflyframework-go/observability => ../observability
replace github.com/fireflyframework/fireflyframework-go/orchestration => ../orchestration
replace github.com/fireflyframework/fireflyframework-go/startercore => ../startercore
replace github.com/fireflyframework/fireflyframework-go/webhooks => ../webhooks
