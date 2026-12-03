package barcodes

import (
	"bytes"
	"errors"
	"fmt"
	"image/png"
	"strconv"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/ean"
)

const DefaultCompanyCode = 1 // TODO: вынести в конфиг, в первоначальное создание, как случайный счетчик 1-99.

// GenerateInternalEAN13 формирует валидную строку EAN-13:
// 2 цифры префикс (20-29) + 2 цифры код компании + 8 цифр ID товара + 1 контрольная цифра
func GenerateInternalEAN13(prefix, companyCode, itemID int) (string, error) {
	if prefix < 20 || prefix > 29 {
		return "", errors.New("префикс для внутренних кодов EAN-13 должен быть в диапазоне 20–29")
	}
	if companyCode < 0 || companyCode > 99 {
		return "", errors.New("код компании должен состоять максимум из 4 цифр (0–99)")
	}
	if itemID < 0 || itemID > 99999999 {
		return "", errors.New("ID товара должен состоять максимум из 6 цифр (0–99999999)")
	}

	base12 := fmt.Sprintf("%02d%02d%08d", prefix, companyCode, itemID)
	checkDigit := calculateGS1CheckDigit(base12)

	return fmt.Sprintf("%s%d", base12, checkDigit), nil
}

// GenerateInternalEAN8 формирует валидную строку EAN-8:
// 2 цифры код компании (00-99) + 5 цифр ID товара (00000-99999) + 1 контрольная цифра
func GenerateInternalEAN8(companyCode, itemID int) (string, error) {
	if companyCode < 0 || companyCode > 99 {
		return "", errors.New("код компании для EAN-8 должен состоять максимум из 2 цифр (0–99)")
	}
	if itemID < 0 || itemID > 99999 {
		return "", errors.New("ID товара для EAN-8 должен состоять максимум из 5 цифр (0–99999)")
	}

	base7 := fmt.Sprintf("%02d%05d", companyCode, itemID)
	checkDigit := calculateGS1CheckDigit(base7)

	return fmt.Sprintf("%s%d", base7, checkDigit), nil
}

// ParseInternalEAN проверяет контрольную сумму и извлекает код компании и ID товара из EAN-8 или EAN-13
func ParseInternalEAN(code string) (*InternalBarcode, error) {
	length := len(code)
	if length != 8 && length != 13 {
		return nil, fmt.Errorf("неверная длина штрихкода (%d): ожидается 8 или 13 символов", length)
	}

	for i := 0; i < length; i++ {
		if code[i] < '0' || code[i] > '9' {
			return nil, errors.New("штрихкод должен содержать только цифры")
		}
	}

	base := code[:length-1]
	expectedCheck := calculateGS1CheckDigit(base)
	actualCheck := int(code[length-1] - '0')
	if expectedCheck != actualCheck {
		return nil, fmt.Errorf("неверная контрольная цифра: ожидалась %d, получена %d", expectedCheck, actualCheck)
	}

	if length == 8 {
		companyCode, _ := strconv.Atoi(code[0:2])
		itemID, _ := strconv.Atoi(code[2:7])

		return &InternalBarcode{
			Format:      "EAN-8",
			Prefix:      0,
			CompanyCode: companyCode,
			ItemID:      itemID,
		}, nil
	}

	prefix, _ := strconv.Atoi(code[0:2])
	if prefix < 20 || prefix > 29 {
		return nil, fmt.Errorf("штрихкод не является внутренним (префикс %02d вне диапазона 20–29)", prefix)
	}

	companyCode, _ := strconv.Atoi(code[2:4])
	itemID, _ := strconv.Atoi(code[4:12])

	return &InternalBarcode{
		Format:      "EAN-13",
		Prefix:      prefix,
		CompanyCode: companyCode,
		ItemID:      itemID,
	}, nil
}

func IsInternalBarcode(code *string, companyCode int) bool {
	if code == nil {
		return false
	}

	if companyCode == 0 {
		companyCode = DefaultCompanyCode
	}

	res, err := ParseInternalEAN(*code)
	if err != nil {
		return false
	}
	if res.Format != "EAN-13" && res.Format != "EAN-8" {
		return false
	}
	if res.CompanyCode != companyCode {
		return false
	}
	if res.Prefix < 20 || res.Prefix > 29 {
		return false
	}

	return true
}

// calculateGS1CheckDigit универсально рассчитывает контрольную цифру для EAN-13 (из 12 цифр) и EAN-8 (из 7 цифр)
func calculateGS1CheckDigit(digits string) int {
	sum := 0
	length := len(digits)

	for i := 0; i < length; i++ {
		digit := int(digits[length-1-i] - '0')
		if i%2 == 0 {
			sum += digit * 3
		} else {
			sum += digit
		}
	}

	remainder := sum % 10
	if remainder == 0 {
		return 0
	}
	return 10 - remainder
}

// GenerateEANPNG генерирует PNG-изображение для любого валидного EAN-13 или EAN-8
func GenerateEANPNG(eanCode string, width, height int) ([]byte, error) {
	// ean.Encode автоматически распознает длину 8 или 13 символов
	bc, err := ean.Encode(eanCode)
	if err != nil {
		return nil, fmt.Errorf("ошибка кодирования EAN: %w", err)
	}

	scaledBC, err := barcode.Scale(bc, width, height)
	if err != nil {
		return nil, fmt.Errorf("ошибка масштабирования изображения: %w", err)
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, scaledBC); err != nil {
		return nil, fmt.Errorf("ошибка сохранения в PNG: %w", err)
	}

	return buf.Bytes(), nil
}
