package main

import s "github.com/egoist/mygo/style"

const (
	railWidth     = 212
	gutter        = 24
	gap           = 12
	controlHeight = 38
	controlRadius = 9
	artRadius     = 15
	columns       = 5
	pageSize      = columns * 2
)

var (
	paper      = s.LightDark(s.Hex("#ffffff"), s.Hex("#19191c"))
	rail       = s.LightDark(s.Hex("#f8f7f7"), s.Hex("#222226"))
	ink        = s.LightDark(s.Hex("#17171a"), s.Hex("#f7f7f9"))
	secondary  = s.LightDark(s.Hex("#5c6068"), s.Hex("#b5b6be"))
	border     = s.LightDark(s.Hex("#e2e2e5"), s.Hex("#39393d"))
	stroke     = s.LightDark(s.Hex("#c6c7cd"), s.Hex("#545459"))
	soft       = s.LightDark(s.Hex("#f0f0f2"), s.Hex("#353539"))
	brand      = s.Hex("#e82230")
	red        = s.LightDark(s.Hex("#d61925"), s.Hex("#ff797e"))
	tint       = s.LightDark(s.Hex("#fce3e3"), s.Hex("#53282d"))
	success    = s.LightDark(s.Hex("#24b858"), s.Hex("#38bc71"))
	white      = s.Hex("#ffffff")
	row        = s.Of(s.Align(s.Center), s.Gap(gap))
	stretch    = s.Of(s.Grow(1), s.MinWidth(0))
	muted      = s.Of(s.FontSize(13), s.TextColor(secondary), s.SingleLine(true))
	idStyle    = s.Of(s.SingleLine(true), s.FontSize(12), s.Font("Menlo"), s.FontWeight(s.Regular))
	heading    = s.Of(s.FontSize(28), s.FontWeight(s.Bold), s.SingleLine(true))
	cover      = s.Of(s.Width(s.Fill), s.AspectRatio(1), s.Radius(artRadius))
	clickable  = s.Of(controlMotion, s.Cursor(s.CursorPointer), s.Pressed(s.Opacity(0.68)), s.Disabled(s.Opacity(0.45), s.Cursor(s.CursorDefault)))
	inputStyle = s.Of(controlMotion, s.Height(controlHeight), s.Radius(controlRadius), s.FontSize(15), s.Background(paper), s.BorderWidth(1), s.BorderColor(stroke), s.Focused(s.BorderColor(red)))
)
