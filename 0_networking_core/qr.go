package main

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/makiuchi-d/gozxing"
	zqr "github.com/makiuchi-d/gozxing/qrcode"
	qrcode "github.com/skip2/go-qrcode"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"strings"
)

func qrPNG(code string) ([]byte, error) {
	c, e := decode(code)
	if e != nil || c.V != 2 {
		return nil, errors.New("Invalid CML2 credential")
	}
	return qrcode.Encode(strings.Join(strings.Fields(code), ""), qrcode.Medium, 640)
}
func qrRead(b []byte) (string, error) {
	cfg, _, e := image.DecodeConfig(bytes.NewReader(b))
	if e != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 4096 || cfg.Height > 4096 {
		return "", errors.New("Unsupported or oversized image")
	}
	img, _, e := image.Decode(bytes.NewReader(b))
	if e != nil {
		return "", e
	}
	bmp, e := gozxing.NewBinaryBitmapFromImage(img)
	if e != nil {
		return "", e
	}
	r, e := zqr.NewQRCodeReader().Decode(bmp, map[gozxing.DecodeHintType]interface{}{gozxing.DecodeHintType_TRY_HARDER: true})
	if e != nil {
		return "", e
	}
	c, e := decode(strings.TrimSpace(r.GetText()))
	if e != nil || c.V != 2 {
		return "", errors.New("QR does not contain a valid CML2 credential")
	}
	return strings.Join(strings.Fields(r.GetText()), ""), nil
}
func qrCommand(enc, dec bool) error {
	if enc == dec {
		return errors.New("Choose one QR operation")
	}
	b, e := io.ReadAll(io.LimitReader(os.Stdin, 16*1024*1024+1))
	if e != nil {
		return e
	}
	if len(b) > 16*1024*1024 {
		return errors.New("QR input too large")
	}
	if enc {
		p, e := qrPNG(string(b))
		if e != nil {
			return e
		}
		return writeAll(os.Stdout, p)
	}
	s, e := qrRead(b)
	if e != nil {
		return e
	}
	_, e = fmt.Fprintln(os.Stdout, s)
	return e
}
