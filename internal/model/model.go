package model

//go:generate msgp

type Size struct {
    Width  int32 `msg:"width"`
    Height int32 `msg:"height"`
}

type Image struct {
    Uri  string `msg:"uri"`
    Size Size   `msg:"size"`
}

type Game struct {
    Id           string   `msg:"id"`
    Name         string   `msg:"name"`
    Type         []string `msg:"type"`
    HowToPlay    string   `msg:"how_to_play"`
    Description  string   `msg:"description"`
    Icon         Image    `msg:"icon"`
    BigIcon      Image    `msg:"big_icon"`
    Banner       Image    `msg:"banner"`
    Flash        Image    `msg:"flash"`
    Link         string   `msg:"link"`
    ShowWebhook  string   `msg:"show_webhook"`
    ClickWebhook string   `msg:"click_webhook"`
}

type GameList struct {
    Games []Game `msg:"games"`
    Total int32  `msg:"total"`
}
