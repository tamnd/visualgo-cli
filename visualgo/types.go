package visualgo

// Algorithm represents a data structure or algorithm visualization on VisualAlgo.
type Algorithm struct {
	Rank  int    `json:"rank"  csv:"rank"  tsv:"rank"`
	Slug  string `json:"slug"  csv:"slug"  tsv:"slug"`
	Title string `json:"title" csv:"title" tsv:"title"`
	Tags  string `json:"tags"  csv:"tags"  tsv:"tags"`
	URL   string `json:"url"   csv:"url"   tsv:"url"`
}
