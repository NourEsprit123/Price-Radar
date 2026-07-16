package models

// Category is a node in the canonical taxonomy tree.
// Parents have Children populated; leaves carry a product Count (0 if empty).
type Category struct {
	ID       int        `json:"id"`
	Name     string     `json:"name"`
	Slug     string     `json:"slug"`
	ParentID *int       `json:"parent_id,omitempty"`
	Count    int        `json:"count"`
	Children []Category `json:"children,omitempty"`
}
