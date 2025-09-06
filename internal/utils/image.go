package utils

import (
	"bytes"
	"encoding/base64"
	"image/png"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/datamatrix"
)

// GenerateDataMatrixBase64 принимает строку и возвращает base64 PNG-картинку data-matrix
func GenerateDataMatrixBase64(data string) (string, error) {
	// Генерируем Data Matrix код
	dmCode, err := datamatrix.Encode(data)
	if err != nil {
		return "", err
	}

	// Меняем размер (например, 200x200 пикселей)
	dmCode, err = barcode.Scale(dmCode, 200, 200)
	if err != nil {
		return "", err
	}

	// Кодируем в PNG
	var buf bytes.Buffer
	err = png.Encode(&buf, dmCode)
	if err != nil {
		return "", err
	}

	// Кодируем в base64
	base64Img := base64.StdEncoding.EncodeToString(buf.Bytes())

	return base64Img, nil
}
