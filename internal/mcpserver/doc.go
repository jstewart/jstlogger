// Package mcpserver lets AI agents query the logbook over the Model Context
// Protocol (https://modelcontextprotocol.io).
//
// New returns a server whose tools search and count QSOs, report award
// progress and look up calls. The tools only read: Config takes interfaces
// without any method that writes, and the caller should also open the logbook
// with logbook.OpenReadOnly. They answer from the logbook alone, with no
// network access, and know nothing of the configuration.
//
// Whatever a tool returns goes to the agent's AI provider. So results are
// capped, and email addresses, which are in a QSO's other ADIF fields or its
// comment, are only returned by get_qso.
//
// The tools are thin. Anything that must be right, such as counts and award
// rules, belongs to the packages they call.
package mcpserver
