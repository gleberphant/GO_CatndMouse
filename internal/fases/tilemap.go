package fases

type TilemapJSON struct {
	Layer []struct {
		Cols int    `json:"width"`
		Rows int    `json:"height"`
		Name string `json:"name"`
		Type string `json:"type"`
		Data []int  `json:"data,omitempty"`

		Objects []struct {
			Gid    int    `json:"gid"`
			Id     int    `json:"id"`
			Name   string `json:"name"`
			Type   string `json:"type"`
			X      int    `json:"x"`
			Y      int    `json:"y"`
			Width  int    `json:"width"`
			Height int    `json:"height"`
		} `json:"objects,omitempty"`
	} `json:"layers"`

	Tilesets []struct {
		Firstgid int    `json:"firstgid"`
		Source   string `json:"source"`
	} `json:"tilesets"`

	Tileheight int `json:"tileheight"`
	Tilewidth  int `json:"tilewidth"`
	Cols       int `json:"width"`
	Rows       int `json:"height"`
}

type TilesetJSON struct {
	Columns     int    `json:"columns"`
	Image       string `json:"image"`
	Imageheight int    `json:"imageheight"`
	Imagewidth  int    `json:"imagewidth"`
	Margin      int    `json:"margin"`
	Name        string `json:"name"`
	Spacing     int    `json:"spacing"`
	Tilecount   int    `json:"tilecount"`
	Tileheight  int    `json:"tileheight"`
	Tilewidth   int    `json:"tilewidth"`
	Type        string `json:"type"`
}
