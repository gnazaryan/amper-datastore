package structs

type Result struct {
	Success       bool   `json:"success"`
	Error         string `json:"error"`
	Authenticated int    `json:"authenticated"` // 0 means authenticated, -1 means not authenticated
}

type Amper struct {
	Id              *int64  `json:"id"`
	Identifier      *int64  `json:"identifier"`
	Name            *string `json:"name"`
	Type            *string `json:"type"`
	Address         *string `json:"address"`
	Port            *string `json:"port"`
	State           *int    `json:"state"`
	StateUpdateDate *string `json:"stateUpdateDate"`
	Usage           *int64  `json:"usage"`
	Limit           *int64  `json:"limit"`
	Directory       *string `json:"directory"`
	Key             *string `json:"key"`
}

type AmperResults struct {
	Result
	Data []Amper `json:"data"`
}

type AmperResult struct {
	Result
	Data *Amper `json:"data"`
}

type KeyValue struct {
	Key       *string `json:"key"`
	Value     *[]byte `json:"value"`
	Name      *string `json:"name"`
	Type      *string `json:"type"`
	Size      *int64  `json:"size"`
	Directory *string `json:"directory"`
}

type Rendition struct {
	Thumbnail     bool    `json:"thumbnail"`
	Rendition     bool    `json:"rendition"`
	Processing    bool    `json:"processing"`
	Viewable      bool    `json:"viewable"`
	FileType      *string `json:"fileType"`
	RenditionType *string `json:"renditionType"`
}

type KeyValueStoreResult struct {
	Result
	Rendition *Rendition `json:"rendition"`
}

type ThumbnailsResult struct {
	Result
	Data map[string]*string
}
