module github.com/un/portal/packages/control-backend

go 1.26.0

require (
	github.com/get-convex/convex-go v0.0.0-20260227041341-96a246cb482f
	github.com/portal/convex-go-client v0.0.0
)

replace github.com/get-convex/convex-go => github.com/un/convex-go v0.0.0-20260227041341-96a246cb482f

replace github.com/portal/convex-go-client => ../../external/convex-go-client
