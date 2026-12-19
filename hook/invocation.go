package hook

// Invocation 一次 HookPoint 执行所需的初始数据
type Invocation struct {
	Id       string
	Point    Point
	Payload  any
	Metadata map[string]any
}

// Result 一次 HookPoint 执行最终返回的数据
type Result struct {
	Payload any
	Action  Action
	Errors  []error
}
