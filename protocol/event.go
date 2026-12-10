package protocol

type AgentEvent string

const (
	EventAgentStart          AgentEvent = "agentStart"
	EventAgentEnd            AgentEvent = "agentEnd"
	EventTurnStart           AgentEvent = "turnStart"
	EventTurnEnd             AgentEvent = "turnEnd"
	EventMessageStart        AgentEvent = "messageStart"
	EventMessageUpdate       AgentEvent = "messageUpdate"
	EventMessageEnd          AgentEvent = "messageEnd"
	EventToolExecutionStart  AgentEvent = "toolStart"
	EventToolExecutionUpdate AgentEvent = "toolUpdate"
	EventToolExecutionEnd    AgentEvent = "toolEnd"
	EventCompaction          AgentEvent = "compaction"
)
