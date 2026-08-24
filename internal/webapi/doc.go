// Package webapi provides the HTTP interface of the hodgkin-hh
// service: the trace and threshold endpoints and the JSON
// request/response types they share with the command line.
//
// Every endpoint returns JSON. A successful request carries
// ok=true and the requested numbers; a failed request carries
// ok=false and a human-readable error string. Errors are never
// swallowed: invalid parameters, unreadable bodies and diverging
// integrations all surface in the response body.
//
// The physical units used by the JSON interface match the classic
// Hodgkin-Huxley convention: volts-in-millivolts, conductances in
// mS/cm^2, currents in uA/cm^2 and time in milliseconds.
package webapi
