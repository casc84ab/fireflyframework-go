module github.com/fireflyframework/fireflyframework-go/starterdomain

go 1.25

require (
	github.com/fireflyframework/fireflyframework-go/eventsourcing v0.0.0-00010101000000-000000000000
	github.com/fireflyframework/fireflyframework-go/startercore v0.0.0-00010101000000-000000000000
)

replace github.com/fireflyframework/fireflyframework-go/eventsourcing => ../eventsourcing
replace github.com/fireflyframework/fireflyframework-go/startercore => ../startercore
