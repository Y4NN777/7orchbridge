// Package domain holds typed requests shared by the controller and runtime.
package domain

type Capture struct {
	Protocol  int    `json:"protocol"`
	Action    string `json:"action"`
	Operation string `json:"operation"`
	Session   string `json:"session"`
	Binding   string `json:"binding"`
	Expires   int64  `json:"expires"`
	Deadline  int64  `json:"deadline"`
	Label     string `json:"label"`
}
