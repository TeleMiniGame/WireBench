package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/rand"
	"runtime"
	"sort"
	"time"

	// msgp
	"protoBench/internal/model"

	// protobuf
	"google.golang.org/protobuf/proto"
	pb "protoBench/proto"

	// flatbuffers
	flatbuffers "github.com/google/flatbuffers/go"
	fbs "protoBench/flatbuffers"

	// SBE（假设生成后包名为 sbe ）
	sbe "protoBench/sbe"
)

const N = 1000

type Encoded struct {
	Name          string
	BytesPerItem  []int
	AllBytes      []byte // 整包（如整体列表编码）；若不适合整体编码则拼接
	EncodeElapsed time.Duration
}

type DecodeResult struct {
	Name            string
	OnceNsPerItem   float64
	RepeatNsPerItem float64
	RepeatTimes     int
	AllocNote       string
}

func main() {
	rand.Seed(42)
	ctx := context.Background()
	_ = ctx

	// ---------- 1) 生成随机数据 ----------
	src := genSample(N)

	// ---------- 2) 编码 ----------
	var payloads []Encoded
	payloads = append(payloads, encodeMsgp(src))
	payloads = append(payloads, encodeProto(src))
	payloads = append(payloads, encodeFlatBuffers(src))
	payloads = append(payloads, encodeSBE(src))
	payloads = append(payloads, encodeJSON(src))

	// ---------- 3) 体积统计 ----------
	sizeLines := make([]string, 0, len(payloads))
	for _, p := range payloads {
		total := 0
		for _, b := range p.BytesPerItem {
			total += b
		}
		gz := gzipSize(p.AllBytes)
		sizeLines = append(sizeLines, fmt.Sprintf("  - %-11s: total=%8d B  avg=%5.1f B/item  gzip=%8d B",
			p.Name, total, float64(total)/float64(N), gz))
	}

	// ---------- 4) 解码性能（单次 / 重复1000次） ----------
	var results []DecodeResult
	for _, p := range payloads {
		once := timeDecodeOnce(p)
		repeat := timeDecodeRepeat(p, 1000)
		results = append(results, DecodeResult{
			Name:            p.Name,
			OnceNsPerItem:   once,
			RepeatNsPerItem: repeat,
			RepeatTimes:     1000,
		})
	}

	// ---------- 5) 排序并输出报告 ----------
	sort.Slice(results, func(i, j int) bool { return results[i].OnceNsPerItem < results[j].OnceNsPerItem })

	fmt.Println()
	fmt.Println("================================= Wire Decode Benchmark =================================")
	fmt.Printf("Date: %s | Go: %s | GOMAXPROCS=%d | N=%d items\n", time.Now().Format(time.RFC3339), runtime.Version(), runtime.GOMAXPROCS(0), N)
	fmt.Println("------------------------------------------------------------------------------------------")
	fmt.Println("Payload Sizes:")
	for _, l := range sizeLines {
		fmt.Println(l)
	}
	fmt.Println("------------------------------------------------------------------------------------------")
	fmt.Printf("%-12s  %-18s  %-22s  Note\n", "Codec", "Decode once (ns/item)", "Decode x1000 (ns/item)")
	for _, r := range results {
		fmt.Printf("%-12s  %-18.1f  %-22.1f  %s\n", r.Name, r.OnceNsPerItem, r.RepeatNsPerItem, r.AllocNote)
	}
	fmt.Println("------------------------------------------------------------------------------------------")
	fmt.Println("* Decode once：每个元素只解码 1 次；Decode x1000：每个元素在同一字节切片上重复解码 1000 次（考察热点路径/复用缓存的吞吐上限）。")
	fmt.Println("* gzip 为整包压缩后的大小，仅作带宽估算参考。")
	fmt.Println("==========================================================================================")
}

// --------------------------------- 数据生成 ---------------------------------

func genSample(n int) model.GameList {
	g := model.GameList{Games: make([]model.Game, n), Total: int32(n)}
	types := [][]string{
		{"Casual"}, {"Puzzle"}, {"Action"}, {"Strategy"}, {"Arcade"},
	}
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("game-%06d", i)
		name := randomTitle()
		link := "https://tgm.host/game/" + id + "/play"
		host := "https://asset.host/cp"
		img := func(w, h int32, path string) model.Image {
			return model.Image{
				Uri:  fmt.Sprintf("%s/%s/%s.png", host, id, path),
				Size: model.Size{Width: w, Height: h},
			}
		}
		g.Games[i] = model.Game{
			Id:           id,
			Name:         name,
			Type:         types[rand.Intn(len(types))],
			HowToPlay:    "",
			Description:  "",
			Icon:         img(256, 256, "icon"),
			BigIcon:      img(512, 512, "big_icon"),
			Banner:       img(580, 390, "banner"),
			Flash:        img(720, 1280, "flash"),
			Link:         link,
			ShowWebhook:  fmt.Sprintf("https://stats.host/api/v1/webhook/show?contentId=%d&appId={_appId_}", 600+rand.Intn(100)),
			ClickWebhook: fmt.Sprintf("https://stats.host/api/v1/webhook/click?contentId=%d&appId={_appId_}", 600+rand.Intn(100)),
		}
	}
	return g
}

func randomTitle() string {
	adjs := []string{"Yatzy", "Mega", "Pop", "Star", "Battle", "Tiny", "Magic", "Royal", "Stone", "Jump"}
	nouns := []string{"Match", "Quest", "Blitz", "Run", "Saga", "Strike", "Clash", "Dash", "Craft", "Arena"}
	return adjs[rand.Intn(len(adjs))] + " " + nouns[rand.Intn(len(nouns))]
}

// --------------------------------- 编码实现 ---------------------------------

func encodeMsgp(src model.GameList) Encoded {
	start := time.Now()
	all := make([]byte, 0, 1<<20)
	per := make([]int, len(src.Games))
	// 单个 item 编码（便于多次解码测试）
	for i := range src.Games {
		b, _ := src.Games[i].MarshalMsg(nil)
		per[i] = len(b)
		all = append(all, u32(len(b))...)
		all = append(all, b...)
	}
	elapsed := time.Since(start)
	return Encoded{Name: "msgp", BytesPerItem: per, AllBytes: all, EncodeElapsed: elapsed}
}

func encodeProto(src model.GameList) Encoded {
	start := time.Now()
	per := make([]int, len(src.Games))
	all := make([]byte, 0, 1<<20)
	for i := range src.Games {
		item := toPBGame(&src.Games[i])
		b, _ := proto.Marshal(item)
		per[i] = len(b)
		all = append(all, u32(len(b))...)
		all = append(all, b...)
	}
	elapsed := time.Since(start)
	return Encoded{Name: "protobuf", BytesPerItem: per, AllBytes: all, EncodeElapsed: elapsed}
}

func encodeFlatBuffers(src model.GameList) Encoded {
	start := time.Now()
	per := make([]int, len(src.Games))
	all := make([]byte, 0, 1<<20)

	for i := range src.Games {
		b := buildFBS(&src.Games[i])
		per[i] = len(b)
		all = append(all, u32(len(b))...)
		all = append(all, b...)
	}
	elapsed := time.Since(start)
	return Encoded{Name: "flatbuffers", BytesPerItem: per, AllBytes: all, EncodeElapsed: elapsed}
}

func encodeSBE(src model.GameList) Encoded {
	start := time.Now()
	per := make([]int, len(src.Games))
	all := make([]byte, 0, 1<<20)

	for i := range src.Games {
		b := sbe.MarshalGame(nil, &src.Games[i])
		per[i] = len(b)
		all = append(all, u32(len(b))...)
		all = append(all, b...)
	}
	elapsed := time.Since(start)
	return Encoded{Name: "sbe", BytesPerItem: per, AllBytes: all, EncodeElapsed: elapsed}
}

func encodeJSON(src model.GameList) Encoded {
	start := time.Now()
	per := make([]int, len(src.Games))
	all := make([]byte, 0, 1<<20)

	for i := range src.Games {
		b, err := json.Marshal(src.Games[i])
		if err != nil {
			panic(err)
		}
		per[i] = len(b)
		all = append(all, u32(len(b))...)
		all = append(all, b...)
	}
	elapsed := time.Since(start)
	return Encoded{Name: "json", BytesPerItem: per, AllBytes: all, EncodeElapsed: elapsed}
}

// 示例：把 Go 结构映射到 Protobuf
func toPBGame(g *model.Game) *pb.Game {
	return &pb.Game{
		Id:           g.Id,
		Name:         g.Name,
		Type:         g.Type,
		HowToPlay:    g.HowToPlay,
		Description:  g.Description,
		Icon:         &pb.Image{Uri: g.Icon.Uri, Size: &pb.Size{Width: g.Icon.Size.Width, Height: g.Icon.Size.Height}},
		BigIcon:      &pb.Image{Uri: g.BigIcon.Uri, Size: &pb.Size{Width: g.BigIcon.Size.Width, Height: g.BigIcon.Size.Height}},
		Banner:       &pb.Image{Uri: g.Banner.Uri, Size: &pb.Size{Width: g.Banner.Size.Width, Height: g.Banner.Size.Height}},
		Flash:        &pb.Image{Uri: g.Flash.Uri, Size: &pb.Size{Width: g.Flash.Size.Width, Height: g.Flash.Size.Height}},
		Link:         g.Link,
		ShowWebhook:  g.ShowWebhook,
		ClickWebhook: g.ClickWebhook,
	}
}

// FlatBuffers builder（为公平起见，这里把解码目标还原到等价 Go struct）
func buildFBS(g *model.Game) []byte {
	b := flatbuffers.NewBuilder(1024)

	str := func(s string) flatbuffers.UOffsetT { return b.CreateString(s) }
	vecStr := func(ss []string) flatbuffers.UOffsetT {
		vs := make([]flatbuffers.UOffsetT, len(ss))
		for i := range ss {
			vs[i] = str(ss[i])
		}
		fbs.GameStartTypeVector(b, len(ss))
		for i := len(vs) - 1; i >= 0; i-- {
			b.PrependUOffsetT(vs[i])
		}
		return b.EndVector(len(ss))
	}
	buildImage := func(img model.Image) (u flatbuffers.UOffsetT) {
		uri := str(img.Uri)
		fbs.ImageStart(b)
		fbs.ImageAddUri(b, uri)
		fbs.ImageAddSize(b, fbs.CreateSize(b, img.Size.Width, img.Size.Height))
		return fbs.ImageEnd(b)
	}

	id := str(g.Id)
	name := str(g.Name)
	typ := vecStr(g.Type)
	htp := str(g.HowToPlay)
	desc := str(g.Description)
	icon := buildImage(g.Icon)
	big := buildImage(g.BigIcon)
	ban := buildImage(g.Banner)
	fl := buildImage(g.Flash)
	link := str(g.Link)
	show := str(g.ShowWebhook)
	click := str(g.ClickWebhook)

	fbs.GameStart(b)
	fbs.GameAddId(b, id)
	fbs.GameAddName(b, name)
	fbs.GameAddType(b, typ)
	fbs.GameAddHowToPlay(b, htp)
	fbs.GameAddDescription(b, desc)
	fbs.GameAddIcon(b, icon)
	fbs.GameAddBigIcon(b, big)
	fbs.GameAddBanner(b, ban)
	fbs.GameAddFlash(b, fl)
	fbs.GameAddLink(b, link)
	fbs.GameAddShowWebhook(b, show)
	fbs.GameAddClickWebhook(b, click)
	game := fbs.GameEnd(b)
	b.Finish(game)
	return b.FinishedBytes()
}

// --------------------------------- 解码计时 ---------------------------------

func timeDecodeOnce(p Encoded) float64 {
	runtime.GC()
	start := time.Now()
	var off int
	for i := 0; i < N; i++ {
		itemLen, n := readU32(p.AllBytes[off:])
		off += n
		buf := p.AllBytes[off : off+itemLen]
		off += itemLen
		switch p.Name {
		case "msgp":
			var g model.Game
			_, _ = g.UnmarshalMsg(buf)
		case "protobuf":
			var g pb.Game
			_ = proto.Unmarshal(buf, &g)
		case "flatbuffers":
			game := fbs.GetRootAsGame(buf, 0)
			// 为公平：把内容投成等价 Go 结构（可改为只访问少数字段对比“零拷贝读取”）
			_ = fromFBS(game)
		case "sbe":
			var g model.Game
			_ = sbe.UnmarshalGame(buf, &g)
		case "json":
			var g model.Game
			_ = json.Unmarshal(buf, &g)
		}
	}
	elapsed := time.Since(start)
	return float64(elapsed.Nanoseconds()) / float64(N)
}

func timeDecodeRepeat(p Encoded, times int) float64 {
	runtime.GC()
	start := time.Now()
	var off int
	for i := 0; i < N; i++ {
		itemLen, n := readU32(p.AllBytes[off:])
		off += n
		buf := p.AllBytes[off : off+itemLen]
		off += itemLen
		switch p.Name {
		case "msgp":
			var g model.Game
			for k := 0; k < times; k++ {
				_, _ = g.UnmarshalMsg(buf)
			}
		case "protobuf":
			var g pb.Game
			for k := 0; k < times; k++ {
				_ = proto.Unmarshal(buf, &g)
			}
		case "flatbuffers":
			for k := 0; k < times; k++ {
				game := fbs.GetRootAsGame(buf, 0)
				_ = fromFBS(game)
			}
		case "sbe":
			var g model.Game
			for k := 0; k < times; k++ {
				_ = sbe.UnmarshalGame(buf, &g)
			}
		case "json":
			var g model.Game
			for k := 0; k < times; k++ {
				_ = json.Unmarshal(buf, &g)
			}
		}
	}
	elapsed := time.Since(start)
	return float64(elapsed.Nanoseconds()) / float64(N*times)
}

// FlatBuffers -> 等价 Go 结构（仅用于“解包到对象”的公平对比）
func fromFBS(g *fbs.Game) model.Game {
	var out model.Game
	out.Id = string(g.Id())
	out.Name = string(g.Name())

	n := g.TypeLength()
	out.Type = make([]string, n)
	for i := 0; i < n; i++ {
		out.Type[i] = string(g.Type(i))
	}

	out.HowToPlay = string(g.HowToPlay())
	out.Description = string(g.Description())
	readImg := func(get func(*fbs.Image) *fbs.Image) model.Image {
		var im fbs.Image
		get(&im)
		return model.Image{
			Uri:  string(im.Uri()),
			Size: model.Size{Width: im.Size(nil).Width(), Height: im.Size(nil).Height()},
		}
	}
	out.Icon = readImg(g.Icon)
	out.BigIcon = readImg(g.BigIcon)
	out.Banner = readImg(g.Banner)
	out.Flash = readImg(g.Flash)
	out.Link = string(g.Link())
	out.ShowWebhook = string(g.ShowWebhook())
	out.ClickWebhook = string(g.ClickWebhook())
	return out
}

// --------------------------------- 工具 ---------------------------------

func gzipSize(b []byte) int {
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	_, _ = zw.Write(b)
	_ = zw.Close()
	return buf.Len()
}

func u32(v int) []byte {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], uint32(v))
	return b[:]
}
func readU32(b []byte) (int, int) {
	if len(b) < 4 {
		return 0, 0
	}
	return int(binary.LittleEndian.Uint32(b[:4])), 4
}
