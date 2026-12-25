package ai18n

// LocationRow is one row of the SQLite variable-location index: a generated
// message variable (message tag, variable name, source text) used at a
// concrete file and 1-based line number. StartByte and EndByte are 0-based
// byte offsets in the UTF-8 file ([StartByte, EndByte)) covering the full
// `i18n.VarName` selector expression, so agents can edit the exact reference
// without searching.
type LocationRow struct {
	Tag       string `json:"tag"`
	Variable  string `json:"variable"`
	Source    string `json:"source"`
	File      string `json:"file"`
	Line      int    `json:"line"`
	StartByte int    `json:"start_byte"`
	EndByte   int    `json:"end_byte"`
}

// LocationFilter narrows a Locations query. Empty fields match everything;
// Tag and Variable match exactly, Source and File match substrings.
type LocationFilter struct {
	Tag      string
	Variable string
	Source   string
	File     string
}
