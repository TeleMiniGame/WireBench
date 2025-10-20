package sbe

import (
	"bytes"
	"sync"

	"protoBench/internal/model"
	game "protoBench/sbe/game"
)

type sliceWriter struct {
	buf []byte
}

func (w *sliceWriter) Write(p []byte) (int, error) {
	w.buf = append(w.buf, p...)
	return len(p), nil
}

var (
	sbeHeaderTemplate = game.SbeGoMessageHeader{
		BlockLength: new(game.Game).SbeBlockLength(),
		TemplateId:  new(game.Game).SbeTemplateId(),
		SchemaId:    new(game.Game).SbeSchemaId(),
		Version:     new(game.Game).SbeSchemaVersion(),
	}
	marshallerPool = sync.Pool{New: func() any { return game.NewSbeGoMarshaller() }}
)

func getMarshaller() *game.SbeGoMarshaller {
	return marshallerPool.Get().(*game.SbeGoMarshaller)
}

func putMarshaller(m *game.SbeGoMarshaller) {
	marshallerPool.Put(m)
}

func MarshalGame(dst []byte, src *model.Game) []byte {
	m := getMarshaller()
	defer putMarshaller(m)

	msg := toSBEGame(src)
	header := sbeHeaderTemplate

	writer := sliceWriter{buf: dst[:0]}
	if err := header.Encode(m, &writer); err != nil {
		panic(err)
	}
	if err := msg.Encode(m, &writer, false); err != nil {
		panic(err)
	}
	return writer.buf
}

func UnmarshalGame(src []byte, out *model.Game) error {
	m := getMarshaller()
	defer putMarshaller(m)

	reader := bytes.NewReader(src)

	var header game.SbeGoMessageHeader
	if err := header.Decode(m, reader); err != nil {
		return err
	}

	var msg game.Game
	if err := msg.Decode(m, reader, header.Version, header.BlockLength, false); err != nil {
		return err
	}

	fromSBEGame(&msg, out)
	return nil
}

func toSBEGame(src *model.Game) game.Game {
	g := game.Game{
		IconWidth:     src.Icon.Size.Width,
		IconHeight:    src.Icon.Size.Height,
		BigIconWidth:  src.BigIcon.Size.Width,
		BigIconHeight: src.BigIcon.Size.Height,
		BannerWidth:   src.Banner.Size.Width,
		BannerHeight:  src.Banner.Size.Height,
		FlashWidth:    src.Flash.Size.Width,
		FlashHeight:   src.Flash.Size.Height,
		Id:            []byte(src.Id),
		Name:          []byte(src.Name),
		HowToPlay:     []byte(src.HowToPlay),
		Description:   []byte(src.Description),
		IconUri:       []byte(src.Icon.Uri),
		BigIconUri:    []byte(src.BigIcon.Uri),
		BannerUri:     []byte(src.Banner.Uri),
		FlashUri:      []byte(src.Flash.Uri),
		Link:          []byte(src.Link),
		ShowWebhook:   []byte(src.ShowWebhook),
		ClickWebhook:  []byte(src.ClickWebhook),
	}

	if len(src.Type) > 0 {
		g.Types = make([]game.GameTypes, len(src.Type))
		for i, t := range src.Type {
			g.Types[i].Value = []byte(t)
		}
	}

	return g
}

func fromSBEGame(src *game.Game, out *model.Game) {
	out.Id = string(src.Id)
	out.Name = string(src.Name)
	out.HowToPlay = string(src.HowToPlay)
	out.Description = string(src.Description)
	out.Link = string(src.Link)
	out.ShowWebhook = string(src.ShowWebhook)
	out.ClickWebhook = string(src.ClickWebhook)

	out.Icon = model.Image{
		Uri:  string(src.IconUri),
		Size: model.Size{Width: src.IconWidth, Height: src.IconHeight},
	}
	out.BigIcon = model.Image{
		Uri:  string(src.BigIconUri),
		Size: model.Size{Width: src.BigIconWidth, Height: src.BigIconHeight},
	}
	out.Banner = model.Image{
		Uri:  string(src.BannerUri),
		Size: model.Size{Width: src.BannerWidth, Height: src.BannerHeight},
	}
	out.Flash = model.Image{
		Uri:  string(src.FlashUri),
		Size: model.Size{Width: src.FlashWidth, Height: src.FlashHeight},
	}

	n := len(src.Types)
	if cap(out.Type) < n {
		out.Type = make([]string, n)
	} else {
		out.Type = out.Type[:n]
	}
	for i := 0; i < n; i++ {
		out.Type[i] = string(src.Types[i].Value)
	}
}
