// Generated SBE (Simple Binary Encoding) message codec

package game

import (
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"math"
	"unicode/utf8"
)

type Game struct {
	IconWidth     int32
	IconHeight    int32
	BigIconWidth  int32
	BigIconHeight int32
	BannerWidth   int32
	BannerHeight  int32
	FlashWidth    int32
	FlashHeight   int32
	Types         []GameTypes
	Id            []byte
	Name          []byte
	HowToPlay     []byte
	Description   []byte
	IconUri       []byte
	BigIconUri    []byte
	BannerUri     []byte
	FlashUri      []byte
	Link          []byte
	ShowWebhook   []byte
	ClickWebhook  []byte
}
type GameTypes struct {
	Value []byte
}

func (g *Game) Encode(_m *SbeGoMarshaller, _w io.Writer, doRangeCheck bool) error {
	if doRangeCheck {
		if err := g.RangeCheck(g.SbeSchemaVersion(), g.SbeSchemaVersion()); err != nil {
			return err
		}
	}
	if err := _m.WriteInt32(_w, g.IconWidth); err != nil {
		return err
	}
	if err := _m.WriteInt32(_w, g.IconHeight); err != nil {
		return err
	}
	if err := _m.WriteInt32(_w, g.BigIconWidth); err != nil {
		return err
	}
	if err := _m.WriteInt32(_w, g.BigIconHeight); err != nil {
		return err
	}
	if err := _m.WriteInt32(_w, g.BannerWidth); err != nil {
		return err
	}
	if err := _m.WriteInt32(_w, g.BannerHeight); err != nil {
		return err
	}
	if err := _m.WriteInt32(_w, g.FlashWidth); err != nil {
		return err
	}
	if err := _m.WriteInt32(_w, g.FlashHeight); err != nil {
		return err
	}
	var TypesBlockLength uint16 = 0
	if err := _m.WriteUint16(_w, TypesBlockLength); err != nil {
		return err
	}
	var TypesNumInGroup uint8 = uint8(len(g.Types))
	if err := _m.WriteUint8(_w, TypesNumInGroup); err != nil {
		return err
	}
	for i := range g.Types {
		if err := g.Types[i].Encode(_m, _w); err != nil {
			return err
		}
	}
	if err := _m.WriteUint32(_w, uint32(len(g.Id))); err != nil {
		return err
	}
	if err := _m.WriteBytes(_w, g.Id); err != nil {
		return err
	}
	if err := _m.WriteUint32(_w, uint32(len(g.Name))); err != nil {
		return err
	}
	if err := _m.WriteBytes(_w, g.Name); err != nil {
		return err
	}
	if err := _m.WriteUint32(_w, uint32(len(g.HowToPlay))); err != nil {
		return err
	}
	if err := _m.WriteBytes(_w, g.HowToPlay); err != nil {
		return err
	}
	if err := _m.WriteUint32(_w, uint32(len(g.Description))); err != nil {
		return err
	}
	if err := _m.WriteBytes(_w, g.Description); err != nil {
		return err
	}
	if err := _m.WriteUint32(_w, uint32(len(g.IconUri))); err != nil {
		return err
	}
	if err := _m.WriteBytes(_w, g.IconUri); err != nil {
		return err
	}
	if err := _m.WriteUint32(_w, uint32(len(g.BigIconUri))); err != nil {
		return err
	}
	if err := _m.WriteBytes(_w, g.BigIconUri); err != nil {
		return err
	}
	if err := _m.WriteUint32(_w, uint32(len(g.BannerUri))); err != nil {
		return err
	}
	if err := _m.WriteBytes(_w, g.BannerUri); err != nil {
		return err
	}
	if err := _m.WriteUint32(_w, uint32(len(g.FlashUri))); err != nil {
		return err
	}
	if err := _m.WriteBytes(_w, g.FlashUri); err != nil {
		return err
	}
	if err := _m.WriteUint32(_w, uint32(len(g.Link))); err != nil {
		return err
	}
	if err := _m.WriteBytes(_w, g.Link); err != nil {
		return err
	}
	if err := _m.WriteUint32(_w, uint32(len(g.ShowWebhook))); err != nil {
		return err
	}
	if err := _m.WriteBytes(_w, g.ShowWebhook); err != nil {
		return err
	}
	if err := _m.WriteUint32(_w, uint32(len(g.ClickWebhook))); err != nil {
		return err
	}
	if err := _m.WriteBytes(_w, g.ClickWebhook); err != nil {
		return err
	}
	return nil
}

func (g *Game) Decode(_m *SbeGoMarshaller, _r io.Reader, actingVersion uint16, blockLength uint16, doRangeCheck bool) error {
	if !g.IconWidthInActingVersion(actingVersion) {
		g.IconWidth = g.IconWidthNullValue()
	} else {
		if err := _m.ReadInt32(_r, &g.IconWidth); err != nil {
			return err
		}
	}
	if !g.IconHeightInActingVersion(actingVersion) {
		g.IconHeight = g.IconHeightNullValue()
	} else {
		if err := _m.ReadInt32(_r, &g.IconHeight); err != nil {
			return err
		}
	}
	if !g.BigIconWidthInActingVersion(actingVersion) {
		g.BigIconWidth = g.BigIconWidthNullValue()
	} else {
		if err := _m.ReadInt32(_r, &g.BigIconWidth); err != nil {
			return err
		}
	}
	if !g.BigIconHeightInActingVersion(actingVersion) {
		g.BigIconHeight = g.BigIconHeightNullValue()
	} else {
		if err := _m.ReadInt32(_r, &g.BigIconHeight); err != nil {
			return err
		}
	}
	if !g.BannerWidthInActingVersion(actingVersion) {
		g.BannerWidth = g.BannerWidthNullValue()
	} else {
		if err := _m.ReadInt32(_r, &g.BannerWidth); err != nil {
			return err
		}
	}
	if !g.BannerHeightInActingVersion(actingVersion) {
		g.BannerHeight = g.BannerHeightNullValue()
	} else {
		if err := _m.ReadInt32(_r, &g.BannerHeight); err != nil {
			return err
		}
	}
	if !g.FlashWidthInActingVersion(actingVersion) {
		g.FlashWidth = g.FlashWidthNullValue()
	} else {
		if err := _m.ReadInt32(_r, &g.FlashWidth); err != nil {
			return err
		}
	}
	if !g.FlashHeightInActingVersion(actingVersion) {
		g.FlashHeight = g.FlashHeightNullValue()
	} else {
		if err := _m.ReadInt32(_r, &g.FlashHeight); err != nil {
			return err
		}
	}
	if actingVersion > g.SbeSchemaVersion() && blockLength > g.SbeBlockLength() {
		io.CopyN(ioutil.Discard, _r, int64(blockLength-g.SbeBlockLength()))
	}

	if g.TypesInActingVersion(actingVersion) {
		var TypesBlockLength uint16
		if err := _m.ReadUint16(_r, &TypesBlockLength); err != nil {
			return err
		}
		var TypesNumInGroup uint8
		if err := _m.ReadUint8(_r, &TypesNumInGroup); err != nil {
			return err
		}
		if cap(g.Types) < int(TypesNumInGroup) {
			g.Types = make([]GameTypes, TypesNumInGroup)
		}
		g.Types = g.Types[:TypesNumInGroup]
		for i := range g.Types {
			if err := g.Types[i].Decode(_m, _r, actingVersion, uint(TypesBlockLength)); err != nil {
				return err
			}
		}
	}

	if g.IdInActingVersion(actingVersion) {
		var IdLength uint32
		if err := _m.ReadUint32(_r, &IdLength); err != nil {
			return err
		}
		if cap(g.Id) < int(IdLength) {
			g.Id = make([]byte, IdLength)
		}
		g.Id = g.Id[:IdLength]
		if err := _m.ReadBytes(_r, g.Id); err != nil {
			return err
		}
	}

	if g.NameInActingVersion(actingVersion) {
		var NameLength uint32
		if err := _m.ReadUint32(_r, &NameLength); err != nil {
			return err
		}
		if cap(g.Name) < int(NameLength) {
			g.Name = make([]byte, NameLength)
		}
		g.Name = g.Name[:NameLength]
		if err := _m.ReadBytes(_r, g.Name); err != nil {
			return err
		}
	}

	if g.HowToPlayInActingVersion(actingVersion) {
		var HowToPlayLength uint32
		if err := _m.ReadUint32(_r, &HowToPlayLength); err != nil {
			return err
		}
		if cap(g.HowToPlay) < int(HowToPlayLength) {
			g.HowToPlay = make([]byte, HowToPlayLength)
		}
		g.HowToPlay = g.HowToPlay[:HowToPlayLength]
		if err := _m.ReadBytes(_r, g.HowToPlay); err != nil {
			return err
		}
	}

	if g.DescriptionInActingVersion(actingVersion) {
		var DescriptionLength uint32
		if err := _m.ReadUint32(_r, &DescriptionLength); err != nil {
			return err
		}
		if cap(g.Description) < int(DescriptionLength) {
			g.Description = make([]byte, DescriptionLength)
		}
		g.Description = g.Description[:DescriptionLength]
		if err := _m.ReadBytes(_r, g.Description); err != nil {
			return err
		}
	}

	if g.IconUriInActingVersion(actingVersion) {
		var IconUriLength uint32
		if err := _m.ReadUint32(_r, &IconUriLength); err != nil {
			return err
		}
		if cap(g.IconUri) < int(IconUriLength) {
			g.IconUri = make([]byte, IconUriLength)
		}
		g.IconUri = g.IconUri[:IconUriLength]
		if err := _m.ReadBytes(_r, g.IconUri); err != nil {
			return err
		}
	}

	if g.BigIconUriInActingVersion(actingVersion) {
		var BigIconUriLength uint32
		if err := _m.ReadUint32(_r, &BigIconUriLength); err != nil {
			return err
		}
		if cap(g.BigIconUri) < int(BigIconUriLength) {
			g.BigIconUri = make([]byte, BigIconUriLength)
		}
		g.BigIconUri = g.BigIconUri[:BigIconUriLength]
		if err := _m.ReadBytes(_r, g.BigIconUri); err != nil {
			return err
		}
	}

	if g.BannerUriInActingVersion(actingVersion) {
		var BannerUriLength uint32
		if err := _m.ReadUint32(_r, &BannerUriLength); err != nil {
			return err
		}
		if cap(g.BannerUri) < int(BannerUriLength) {
			g.BannerUri = make([]byte, BannerUriLength)
		}
		g.BannerUri = g.BannerUri[:BannerUriLength]
		if err := _m.ReadBytes(_r, g.BannerUri); err != nil {
			return err
		}
	}

	if g.FlashUriInActingVersion(actingVersion) {
		var FlashUriLength uint32
		if err := _m.ReadUint32(_r, &FlashUriLength); err != nil {
			return err
		}
		if cap(g.FlashUri) < int(FlashUriLength) {
			g.FlashUri = make([]byte, FlashUriLength)
		}
		g.FlashUri = g.FlashUri[:FlashUriLength]
		if err := _m.ReadBytes(_r, g.FlashUri); err != nil {
			return err
		}
	}

	if g.LinkInActingVersion(actingVersion) {
		var LinkLength uint32
		if err := _m.ReadUint32(_r, &LinkLength); err != nil {
			return err
		}
		if cap(g.Link) < int(LinkLength) {
			g.Link = make([]byte, LinkLength)
		}
		g.Link = g.Link[:LinkLength]
		if err := _m.ReadBytes(_r, g.Link); err != nil {
			return err
		}
	}

	if g.ShowWebhookInActingVersion(actingVersion) {
		var ShowWebhookLength uint32
		if err := _m.ReadUint32(_r, &ShowWebhookLength); err != nil {
			return err
		}
		if cap(g.ShowWebhook) < int(ShowWebhookLength) {
			g.ShowWebhook = make([]byte, ShowWebhookLength)
		}
		g.ShowWebhook = g.ShowWebhook[:ShowWebhookLength]
		if err := _m.ReadBytes(_r, g.ShowWebhook); err != nil {
			return err
		}
	}

	if g.ClickWebhookInActingVersion(actingVersion) {
		var ClickWebhookLength uint32
		if err := _m.ReadUint32(_r, &ClickWebhookLength); err != nil {
			return err
		}
		if cap(g.ClickWebhook) < int(ClickWebhookLength) {
			g.ClickWebhook = make([]byte, ClickWebhookLength)
		}
		g.ClickWebhook = g.ClickWebhook[:ClickWebhookLength]
		if err := _m.ReadBytes(_r, g.ClickWebhook); err != nil {
			return err
		}
	}
	if doRangeCheck {
		if err := g.RangeCheck(actingVersion, g.SbeSchemaVersion()); err != nil {
			return err
		}
	}
	return nil
}

func (g *Game) RangeCheck(actingVersion uint16, schemaVersion uint16) error {
	if g.IconWidthInActingVersion(actingVersion) {
		if g.IconWidth < g.IconWidthMinValue() || g.IconWidth > g.IconWidthMaxValue() {
			return fmt.Errorf("Range check failed on g.IconWidth (%v < %v > %v)", g.IconWidthMinValue(), g.IconWidth, g.IconWidthMaxValue())
		}
	}
	if g.IconHeightInActingVersion(actingVersion) {
		if g.IconHeight < g.IconHeightMinValue() || g.IconHeight > g.IconHeightMaxValue() {
			return fmt.Errorf("Range check failed on g.IconHeight (%v < %v > %v)", g.IconHeightMinValue(), g.IconHeight, g.IconHeightMaxValue())
		}
	}
	if g.BigIconWidthInActingVersion(actingVersion) {
		if g.BigIconWidth < g.BigIconWidthMinValue() || g.BigIconWidth > g.BigIconWidthMaxValue() {
			return fmt.Errorf("Range check failed on g.BigIconWidth (%v < %v > %v)", g.BigIconWidthMinValue(), g.BigIconWidth, g.BigIconWidthMaxValue())
		}
	}
	if g.BigIconHeightInActingVersion(actingVersion) {
		if g.BigIconHeight < g.BigIconHeightMinValue() || g.BigIconHeight > g.BigIconHeightMaxValue() {
			return fmt.Errorf("Range check failed on g.BigIconHeight (%v < %v > %v)", g.BigIconHeightMinValue(), g.BigIconHeight, g.BigIconHeightMaxValue())
		}
	}
	if g.BannerWidthInActingVersion(actingVersion) {
		if g.BannerWidth < g.BannerWidthMinValue() || g.BannerWidth > g.BannerWidthMaxValue() {
			return fmt.Errorf("Range check failed on g.BannerWidth (%v < %v > %v)", g.BannerWidthMinValue(), g.BannerWidth, g.BannerWidthMaxValue())
		}
	}
	if g.BannerHeightInActingVersion(actingVersion) {
		if g.BannerHeight < g.BannerHeightMinValue() || g.BannerHeight > g.BannerHeightMaxValue() {
			return fmt.Errorf("Range check failed on g.BannerHeight (%v < %v > %v)", g.BannerHeightMinValue(), g.BannerHeight, g.BannerHeightMaxValue())
		}
	}
	if g.FlashWidthInActingVersion(actingVersion) {
		if g.FlashWidth < g.FlashWidthMinValue() || g.FlashWidth > g.FlashWidthMaxValue() {
			return fmt.Errorf("Range check failed on g.FlashWidth (%v < %v > %v)", g.FlashWidthMinValue(), g.FlashWidth, g.FlashWidthMaxValue())
		}
	}
	if g.FlashHeightInActingVersion(actingVersion) {
		if g.FlashHeight < g.FlashHeightMinValue() || g.FlashHeight > g.FlashHeightMaxValue() {
			return fmt.Errorf("Range check failed on g.FlashHeight (%v < %v > %v)", g.FlashHeightMinValue(), g.FlashHeight, g.FlashHeightMaxValue())
		}
	}
	for i := range g.Types {
		if err := g.Types[i].RangeCheck(actingVersion, schemaVersion); err != nil {
			return err
		}
	}
	if !utf8.Valid(g.Id[:]) {
		return errors.New("g.Id failed UTF-8 validation")
	}
	if !utf8.Valid(g.Name[:]) {
		return errors.New("g.Name failed UTF-8 validation")
	}
	if !utf8.Valid(g.HowToPlay[:]) {
		return errors.New("g.HowToPlay failed UTF-8 validation")
	}
	if !utf8.Valid(g.Description[:]) {
		return errors.New("g.Description failed UTF-8 validation")
	}
	if !utf8.Valid(g.IconUri[:]) {
		return errors.New("g.IconUri failed UTF-8 validation")
	}
	if !utf8.Valid(g.BigIconUri[:]) {
		return errors.New("g.BigIconUri failed UTF-8 validation")
	}
	if !utf8.Valid(g.BannerUri[:]) {
		return errors.New("g.BannerUri failed UTF-8 validation")
	}
	if !utf8.Valid(g.FlashUri[:]) {
		return errors.New("g.FlashUri failed UTF-8 validation")
	}
	if !utf8.Valid(g.Link[:]) {
		return errors.New("g.Link failed UTF-8 validation")
	}
	if !utf8.Valid(g.ShowWebhook[:]) {
		return errors.New("g.ShowWebhook failed UTF-8 validation")
	}
	if !utf8.Valid(g.ClickWebhook[:]) {
		return errors.New("g.ClickWebhook failed UTF-8 validation")
	}
	return nil
}

func GameInit(g *Game) {
	return
}

func (g *GameTypes) Encode(_m *SbeGoMarshaller, _w io.Writer) error {
	if err := _m.WriteUint32(_w, uint32(len(g.Value))); err != nil {
		return err
	}
	if err := _m.WriteBytes(_w, g.Value); err != nil {
		return err
	}
	return nil
}

func (g *GameTypes) Decode(_m *SbeGoMarshaller, _r io.Reader, actingVersion uint16, blockLength uint) error {
	if actingVersion > g.SbeSchemaVersion() && blockLength > g.SbeBlockLength() {
		io.CopyN(ioutil.Discard, _r, int64(blockLength-g.SbeBlockLength()))
	}

	if g.ValueInActingVersion(actingVersion) {
		var ValueLength uint32
		if err := _m.ReadUint32(_r, &ValueLength); err != nil {
			return err
		}
		if cap(g.Value) < int(ValueLength) {
			g.Value = make([]byte, ValueLength)
		}
		g.Value = g.Value[:ValueLength]
		if err := _m.ReadBytes(_r, g.Value); err != nil {
			return err
		}
	}
	return nil
}

func (g *GameTypes) RangeCheck(actingVersion uint16, schemaVersion uint16) error {
	if !utf8.Valid(g.Value[:]) {
		return errors.New("g.Value failed UTF-8 validation")
	}
	return nil
}

func GameTypesInit(g *GameTypes) {
	return
}

func (*Game) SbeBlockLength() (blockLength uint16) {
	return 32
}

func (*Game) SbeTemplateId() (templateId uint16) {
	return 1
}

func (*Game) SbeSchemaId() (schemaId uint16) {
	return 1
}

func (*Game) SbeSchemaVersion() (schemaVersion uint16) {
	return 1
}

func (*Game) SbeSemanticType() (semanticType []byte) {
	return []byte("")
}

func (*Game) SbeSemanticVersion() (semanticVersion string) {
	return "1.0.0"
}

func (*Game) IconWidthId() uint16 {
	return 1
}

func (*Game) IconWidthSinceVersion() uint16 {
	return 0
}

func (g *Game) IconWidthInActingVersion(actingVersion uint16) bool {
	return actingVersion >= g.IconWidthSinceVersion()
}

func (*Game) IconWidthDeprecated() uint16 {
	return 0
}

func (*Game) IconWidthMetaAttribute(meta int) string {
	switch meta {
	case 1:
		return ""
	case 2:
		return ""
	case 3:
		return ""
	case 4:
		return "required"
	}
	return ""
}

func (*Game) IconWidthMinValue() int32 {
	return math.MinInt32 + 1
}

func (*Game) IconWidthMaxValue() int32 {
	return math.MaxInt32
}

func (*Game) IconWidthNullValue() int32 {
	return math.MinInt32
}

func (*Game) IconHeightId() uint16 {
	return 2
}

func (*Game) IconHeightSinceVersion() uint16 {
	return 0
}

func (g *Game) IconHeightInActingVersion(actingVersion uint16) bool {
	return actingVersion >= g.IconHeightSinceVersion()
}

func (*Game) IconHeightDeprecated() uint16 {
	return 0
}

func (*Game) IconHeightMetaAttribute(meta int) string {
	switch meta {
	case 1:
		return ""
	case 2:
		return ""
	case 3:
		return ""
	case 4:
		return "required"
	}
	return ""
}

func (*Game) IconHeightMinValue() int32 {
	return math.MinInt32 + 1
}

func (*Game) IconHeightMaxValue() int32 {
	return math.MaxInt32
}

func (*Game) IconHeightNullValue() int32 {
	return math.MinInt32
}

func (*Game) BigIconWidthId() uint16 {
	return 3
}

func (*Game) BigIconWidthSinceVersion() uint16 {
	return 0
}

func (g *Game) BigIconWidthInActingVersion(actingVersion uint16) bool {
	return actingVersion >= g.BigIconWidthSinceVersion()
}

func (*Game) BigIconWidthDeprecated() uint16 {
	return 0
}

func (*Game) BigIconWidthMetaAttribute(meta int) string {
	switch meta {
	case 1:
		return ""
	case 2:
		return ""
	case 3:
		return ""
	case 4:
		return "required"
	}
	return ""
}

func (*Game) BigIconWidthMinValue() int32 {
	return math.MinInt32 + 1
}

func (*Game) BigIconWidthMaxValue() int32 {
	return math.MaxInt32
}

func (*Game) BigIconWidthNullValue() int32 {
	return math.MinInt32
}

func (*Game) BigIconHeightId() uint16 {
	return 4
}

func (*Game) BigIconHeightSinceVersion() uint16 {
	return 0
}

func (g *Game) BigIconHeightInActingVersion(actingVersion uint16) bool {
	return actingVersion >= g.BigIconHeightSinceVersion()
}

func (*Game) BigIconHeightDeprecated() uint16 {
	return 0
}

func (*Game) BigIconHeightMetaAttribute(meta int) string {
	switch meta {
	case 1:
		return ""
	case 2:
		return ""
	case 3:
		return ""
	case 4:
		return "required"
	}
	return ""
}

func (*Game) BigIconHeightMinValue() int32 {
	return math.MinInt32 + 1
}

func (*Game) BigIconHeightMaxValue() int32 {
	return math.MaxInt32
}

func (*Game) BigIconHeightNullValue() int32 {
	return math.MinInt32
}

func (*Game) BannerWidthId() uint16 {
	return 5
}

func (*Game) BannerWidthSinceVersion() uint16 {
	return 0
}

func (g *Game) BannerWidthInActingVersion(actingVersion uint16) bool {
	return actingVersion >= g.BannerWidthSinceVersion()
}

func (*Game) BannerWidthDeprecated() uint16 {
	return 0
}

func (*Game) BannerWidthMetaAttribute(meta int) string {
	switch meta {
	case 1:
		return ""
	case 2:
		return ""
	case 3:
		return ""
	case 4:
		return "required"
	}
	return ""
}

func (*Game) BannerWidthMinValue() int32 {
	return math.MinInt32 + 1
}

func (*Game) BannerWidthMaxValue() int32 {
	return math.MaxInt32
}

func (*Game) BannerWidthNullValue() int32 {
	return math.MinInt32
}

func (*Game) BannerHeightId() uint16 {
	return 6
}

func (*Game) BannerHeightSinceVersion() uint16 {
	return 0
}

func (g *Game) BannerHeightInActingVersion(actingVersion uint16) bool {
	return actingVersion >= g.BannerHeightSinceVersion()
}

func (*Game) BannerHeightDeprecated() uint16 {
	return 0
}

func (*Game) BannerHeightMetaAttribute(meta int) string {
	switch meta {
	case 1:
		return ""
	case 2:
		return ""
	case 3:
		return ""
	case 4:
		return "required"
	}
	return ""
}

func (*Game) BannerHeightMinValue() int32 {
	return math.MinInt32 + 1
}

func (*Game) BannerHeightMaxValue() int32 {
	return math.MaxInt32
}

func (*Game) BannerHeightNullValue() int32 {
	return math.MinInt32
}

func (*Game) FlashWidthId() uint16 {
	return 7
}

func (*Game) FlashWidthSinceVersion() uint16 {
	return 0
}

func (g *Game) FlashWidthInActingVersion(actingVersion uint16) bool {
	return actingVersion >= g.FlashWidthSinceVersion()
}

func (*Game) FlashWidthDeprecated() uint16 {
	return 0
}

func (*Game) FlashWidthMetaAttribute(meta int) string {
	switch meta {
	case 1:
		return ""
	case 2:
		return ""
	case 3:
		return ""
	case 4:
		return "required"
	}
	return ""
}

func (*Game) FlashWidthMinValue() int32 {
	return math.MinInt32 + 1
}

func (*Game) FlashWidthMaxValue() int32 {
	return math.MaxInt32
}

func (*Game) FlashWidthNullValue() int32 {
	return math.MinInt32
}

func (*Game) FlashHeightId() uint16 {
	return 8
}

func (*Game) FlashHeightSinceVersion() uint16 {
	return 0
}

func (g *Game) FlashHeightInActingVersion(actingVersion uint16) bool {
	return actingVersion >= g.FlashHeightSinceVersion()
}

func (*Game) FlashHeightDeprecated() uint16 {
	return 0
}

func (*Game) FlashHeightMetaAttribute(meta int) string {
	switch meta {
	case 1:
		return ""
	case 2:
		return ""
	case 3:
		return ""
	case 4:
		return "required"
	}
	return ""
}

func (*Game) FlashHeightMinValue() int32 {
	return math.MinInt32 + 1
}

func (*Game) FlashHeightMaxValue() int32 {
	return math.MaxInt32
}

func (*Game) FlashHeightNullValue() int32 {
	return math.MinInt32
}

func (*GameTypes) ValueMetaAttribute(meta int) string {
	switch meta {
	case 1:
		return ""
	case 2:
		return ""
	case 3:
		return ""
	case 4:
		return "required"
	}
	return ""
}

func (*GameTypes) ValueSinceVersion() uint16 {
	return 0
}

func (g *GameTypes) ValueInActingVersion(actingVersion uint16) bool {
	return actingVersion >= g.ValueSinceVersion()
}

func (*GameTypes) ValueDeprecated() uint16 {
	return 0
}

func (GameTypes) ValueCharacterEncoding() string {
	return "UTF-8"
}

func (GameTypes) ValueHeaderLength() uint64 {
	return 4
}

func (*Game) TypesId() uint16 {
	return 9
}

func (*Game) TypesSinceVersion() uint16 {
	return 0
}

func (g *Game) TypesInActingVersion(actingVersion uint16) bool {
	return actingVersion >= g.TypesSinceVersion()
}

func (*Game) TypesDeprecated() uint16 {
	return 0
}

func (*GameTypes) SbeBlockLength() (blockLength uint) {
	return 0
}

func (*GameTypes) SbeSchemaVersion() (schemaVersion uint16) {
	return 1
}

func (*Game) IdMetaAttribute(meta int) string {
	switch meta {
	case 1:
		return ""
	case 2:
		return ""
	case 3:
		return ""
	case 4:
		return "required"
	}
	return ""
}

func (*Game) IdSinceVersion() uint16 {
	return 0
}

func (g *Game) IdInActingVersion(actingVersion uint16) bool {
	return actingVersion >= g.IdSinceVersion()
}

func (*Game) IdDeprecated() uint16 {
	return 0
}

func (Game) IdCharacterEncoding() string {
	return "UTF-8"
}

func (Game) IdHeaderLength() uint64 {
	return 4
}

func (*Game) NameMetaAttribute(meta int) string {
	switch meta {
	case 1:
		return ""
	case 2:
		return ""
	case 3:
		return ""
	case 4:
		return "required"
	}
	return ""
}

func (*Game) NameSinceVersion() uint16 {
	return 0
}

func (g *Game) NameInActingVersion(actingVersion uint16) bool {
	return actingVersion >= g.NameSinceVersion()
}

func (*Game) NameDeprecated() uint16 {
	return 0
}

func (Game) NameCharacterEncoding() string {
	return "UTF-8"
}

func (Game) NameHeaderLength() uint64 {
	return 4
}

func (*Game) HowToPlayMetaAttribute(meta int) string {
	switch meta {
	case 1:
		return ""
	case 2:
		return ""
	case 3:
		return ""
	case 4:
		return "required"
	}
	return ""
}

func (*Game) HowToPlaySinceVersion() uint16 {
	return 0
}

func (g *Game) HowToPlayInActingVersion(actingVersion uint16) bool {
	return actingVersion >= g.HowToPlaySinceVersion()
}

func (*Game) HowToPlayDeprecated() uint16 {
	return 0
}

func (Game) HowToPlayCharacterEncoding() string {
	return "UTF-8"
}

func (Game) HowToPlayHeaderLength() uint64 {
	return 4
}

func (*Game) DescriptionMetaAttribute(meta int) string {
	switch meta {
	case 1:
		return ""
	case 2:
		return ""
	case 3:
		return ""
	case 4:
		return "required"
	}
	return ""
}

func (*Game) DescriptionSinceVersion() uint16 {
	return 0
}

func (g *Game) DescriptionInActingVersion(actingVersion uint16) bool {
	return actingVersion >= g.DescriptionSinceVersion()
}

func (*Game) DescriptionDeprecated() uint16 {
	return 0
}

func (Game) DescriptionCharacterEncoding() string {
	return "UTF-8"
}

func (Game) DescriptionHeaderLength() uint64 {
	return 4
}

func (*Game) IconUriMetaAttribute(meta int) string {
	switch meta {
	case 1:
		return ""
	case 2:
		return ""
	case 3:
		return ""
	case 4:
		return "required"
	}
	return ""
}

func (*Game) IconUriSinceVersion() uint16 {
	return 0
}

func (g *Game) IconUriInActingVersion(actingVersion uint16) bool {
	return actingVersion >= g.IconUriSinceVersion()
}

func (*Game) IconUriDeprecated() uint16 {
	return 0
}

func (Game) IconUriCharacterEncoding() string {
	return "UTF-8"
}

func (Game) IconUriHeaderLength() uint64 {
	return 4
}

func (*Game) BigIconUriMetaAttribute(meta int) string {
	switch meta {
	case 1:
		return ""
	case 2:
		return ""
	case 3:
		return ""
	case 4:
		return "required"
	}
	return ""
}

func (*Game) BigIconUriSinceVersion() uint16 {
	return 0
}

func (g *Game) BigIconUriInActingVersion(actingVersion uint16) bool {
	return actingVersion >= g.BigIconUriSinceVersion()
}

func (*Game) BigIconUriDeprecated() uint16 {
	return 0
}

func (Game) BigIconUriCharacterEncoding() string {
	return "UTF-8"
}

func (Game) BigIconUriHeaderLength() uint64 {
	return 4
}

func (*Game) BannerUriMetaAttribute(meta int) string {
	switch meta {
	case 1:
		return ""
	case 2:
		return ""
	case 3:
		return ""
	case 4:
		return "required"
	}
	return ""
}

func (*Game) BannerUriSinceVersion() uint16 {
	return 0
}

func (g *Game) BannerUriInActingVersion(actingVersion uint16) bool {
	return actingVersion >= g.BannerUriSinceVersion()
}

func (*Game) BannerUriDeprecated() uint16 {
	return 0
}

func (Game) BannerUriCharacterEncoding() string {
	return "UTF-8"
}

func (Game) BannerUriHeaderLength() uint64 {
	return 4
}

func (*Game) FlashUriMetaAttribute(meta int) string {
	switch meta {
	case 1:
		return ""
	case 2:
		return ""
	case 3:
		return ""
	case 4:
		return "required"
	}
	return ""
}

func (*Game) FlashUriSinceVersion() uint16 {
	return 0
}

func (g *Game) FlashUriInActingVersion(actingVersion uint16) bool {
	return actingVersion >= g.FlashUriSinceVersion()
}

func (*Game) FlashUriDeprecated() uint16 {
	return 0
}

func (Game) FlashUriCharacterEncoding() string {
	return "UTF-8"
}

func (Game) FlashUriHeaderLength() uint64 {
	return 4
}

func (*Game) LinkMetaAttribute(meta int) string {
	switch meta {
	case 1:
		return ""
	case 2:
		return ""
	case 3:
		return ""
	case 4:
		return "required"
	}
	return ""
}

func (*Game) LinkSinceVersion() uint16 {
	return 0
}

func (g *Game) LinkInActingVersion(actingVersion uint16) bool {
	return actingVersion >= g.LinkSinceVersion()
}

func (*Game) LinkDeprecated() uint16 {
	return 0
}

func (Game) LinkCharacterEncoding() string {
	return "UTF-8"
}

func (Game) LinkHeaderLength() uint64 {
	return 4
}

func (*Game) ShowWebhookMetaAttribute(meta int) string {
	switch meta {
	case 1:
		return ""
	case 2:
		return ""
	case 3:
		return ""
	case 4:
		return "required"
	}
	return ""
}

func (*Game) ShowWebhookSinceVersion() uint16 {
	return 0
}

func (g *Game) ShowWebhookInActingVersion(actingVersion uint16) bool {
	return actingVersion >= g.ShowWebhookSinceVersion()
}

func (*Game) ShowWebhookDeprecated() uint16 {
	return 0
}

func (Game) ShowWebhookCharacterEncoding() string {
	return "UTF-8"
}

func (Game) ShowWebhookHeaderLength() uint64 {
	return 4
}

func (*Game) ClickWebhookMetaAttribute(meta int) string {
	switch meta {
	case 1:
		return ""
	case 2:
		return ""
	case 3:
		return ""
	case 4:
		return "required"
	}
	return ""
}

func (*Game) ClickWebhookSinceVersion() uint16 {
	return 0
}

func (g *Game) ClickWebhookInActingVersion(actingVersion uint16) bool {
	return actingVersion >= g.ClickWebhookSinceVersion()
}

func (*Game) ClickWebhookDeprecated() uint16 {
	return 0
}

func (Game) ClickWebhookCharacterEncoding() string {
	return "UTF-8"
}

func (Game) ClickWebhookHeaderLength() uint64 {
	return 4
}
