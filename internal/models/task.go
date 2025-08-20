package models

// Task describes a single to‑do item.
//
// The `ID` field corresponds to the MongoDB document identifier and is
// represented as a hexadecimal string when returned to API clients. The
// `Title` and `Description` fields hold the human readable metadata for
// each task. All fields are tagged for JSON so that responses from the
// lambda functions serialize cleanly.
//
// Note: the BSON tags are intentionally omitted here. The database layer
// explicitly sets and reads fields to provide more control over the
// conversion of ObjectIDs to strings.
type Task struct {
	ID          string `json:"id,omitempty"`
	Title       string `json:"title"`
	Description string `json:"description"`
}
