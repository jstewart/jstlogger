// Package mcpserver lets AI agents query the logbook over the Model Context
// Protocol (https://modelcontextprotocol.io).
//
// New returns a server whose tools search and count QSOs, report award
// progress and look up calls. These tools only read: Config.Logbook has no
// method that writes, and the caller should open the logbook with
// logbook.OpenReadOnly. They answer from the logbook alone, with no network
// access, and know nothing of the configuration but the station profiles.
//
// Only when Config has a Writer does New add tools that log, edit and tag
// QSOs. They check what they write with qsoentry, as the New QSO screen
// does, tag what they log or edit with AgentTag, and keep limits in code:
// they can't delete, can't remove AgentTag and tag a bounded number of QSOs
// per call. Text in the log could try to steer the agent, so the limits
// don't rely on the agent following its instructions.
//
// Whatever a tool returns goes to the agent's AI provider. So results are
// capped, and email addresses, which are in a QSO's other ADIF fields or its
// comment, are only returned by get_qso.
//
// The tools are thin. Anything that must be right, such as counts and award
// rules, belongs to the packages they call.
package mcpserver
