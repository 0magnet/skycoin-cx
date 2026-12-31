package cxabihostserver

// CxAbiHostServerAgentKeySizeBytes is the size of the key of an agent.
const CxAbiHostServerAgentKeySizeBytes = 32

// CxAbiHostServerAgentKey is the secret that the caller gives to one agent. Every user
// of the computer can reach the port, so an agent without it gets no connection.
type CxAbiHostServerAgentKey [CxAbiHostServerAgentKeySizeBytes]byte
