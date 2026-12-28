package gs1

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

/* --- Пример проверки ---
// 1. Пример КИЗ «Честный ЗНАК» с разделителями GS (\x1d) и префиксом сканера ]d2
scanCZ := "]d20104601234567890215'ABCdEf12345\x1d91EE06\x1d92dGVzdGNyeXB0b3NpZ25hdHVyZTEyMzQ1Njc4OTA="
parsedCZ, err := ParseGS1(scanCZ)
if err != nil {
	panic(err)
}
fmt.Printf("КИЗ -> GTIN: %s | EAN13: %s | Serial: %s | UniqueCIS: %s | Crypto: %v\n",
	parsedCZ.GTIN, parsedCZ.EAN13, parsedCZ.Serial, parsedCZ.UniqueCIS, parsedCZ.HasCrypto)

// 2. Пример фармацевтики / продуктов (ЕС/США/ЕАЭС): GTIN + Срок годности + Партия + Серийный номер
scanPharma := "01034531200000111728120010LOT9988\x1d21SN777666"
parsedPharma, err := ParseGS1(scanPharma)
if err != nil {
	panic(err)
}
fmt.Printf("Фарма -> GTIN: %s | Годен до: %s | Партия: %s | Serial: %s\n",
	parsedPharma.GTIN, parsedPharma.ExpiryDate.Format("2006-01-02"), parsedPharma.BatchLot, parsedPharma.Serial)

// 3. Пример транспортной палеты SSCC (GS1-128)
scanSSCC := "]C100346012345000000018"
parsedSSCC, err := ParseGS1(scanSSCC)
if err != nil {
	panic(err)
}
fmt.Printf("Палета -> SSCC: %s\n", parsedSSCC.SSCC)
*/

const gsSeparator = '\x1d' // ASCII 29 (Group Separator)

// Data хранит распарсенные стандартные поля GS1 и все найденные AI-теги
type Data struct {
	Raw        string            // исходная строка со сканера
	CleanRaw   string            // очищенная от префиксов ]d2 / ]C1 строка (для передачи в УПД/МойСклад)
	SSCC       string            // AI (00): код транспортной упаковки (18 цифр)
	GTIN       string            // AI (01): код товара (14 цифр)
	EAN13      string            // производный EAN-13 (если GTIN начинается с '0')
	BatchLot   string            // AI (10): номер партии / лота
	ProdDate   *time.Time        // AI (11): дата производства
	ExpiryDate *time.Time        // AI (17): срок годности (годен до)
	Serial     string            // AI (21): серийный номер экземпляра
	UniqueCIS  string            // уникальный ключ экземпляра: "01<GTIN>21<Serial>" (для защиты от дублей)
	CryptoKey  string            // AI (91): ключ проверки (Честный ЗНАК)
	CryptoSign string            // AI (92) или (93): криптохвост
	HasCrypto  bool              // признак наличия криптографической части
	AllFields  map[string]string // все распознанные AI в формате "AI" -> "Value"
}

// aiRule описывает правило разбора конкретного Application Identifier (AI)
type aiRule struct {
	code     string
	fixedLen int // > 0 если длина значения строго фиксирована; 0 если до символа GS (\x1d)
	maxLen   int // максимальная длина для полей переменной длины
}

// Базовый словарь стандарта GS1 (легко расширяется при необходимости)
var gs1Dictionary = []aiRule{
	{code: "00", fixedLen: 18},             // SSCC (Serial Shipping Container Code)
	{code: "01", fixedLen: 14},             // GTIN
	{code: "02", fixedLen: 14},             // GTIN вложенных единиц
	{code: "10", fixedLen: 0, maxLen: 20},  // Batch / Lot (Партия)
	{code: "11", fixedLen: 6},              // Production Date (YYMMDD)
	{code: "13", fixedLen: 6},              // Packaging Date (YYMMDD)
	{code: "15", fixedLen: 6},              // Best Before Date (YYMMDD)
	{code: "17", fixedLen: 6},              // Expiration Date (YYMMDD)
	{code: "20", fixedLen: 2},              // Internal Product Variant
	{code: "21", fixedLen: 0, maxLen: 20},  // Serial Number
	{code: "22", fixedLen: 0, maxLen: 20},  // Consumer Product Variant
	{code: "30", fixedLen: 0, maxLen: 8},   // Variable Count (количество штук)
	{code: "37", fixedLen: 0, maxLen: 8},   // Count of Trade Items
	{code: "91", fixedLen: 0, maxLen: 90},  // Company Internal / КИЗ ключ проверки (4 символа)
	{code: "92", fixedLen: 0, maxLen: 90},  // Company Internal / КИЗ криптохвост (44 символа)
	{code: "93", fixedLen: 0, maxLen: 90},  // Company Internal / КИЗ новый криптохвост
	{code: "240", fixedLen: 0, maxLen: 30}, // Дополнительный артикул производителя
	{code: "3100", fixedLen: 6},            // Вес нетто в кг (0 знаков после запятой)
	{code: "3101", fixedLen: 6},            // Вес нетто в кг (1 знак)
	{code: "3102", fixedLen: 6},            // Вес нетто в кг (2 знака)
	{code: "3103", fixedLen: 6},            // Вес нетто в кг (3 знака, в граммах)
}

// ParseGS1 разбирает сырую строку со сканера ТСД в структурированный вид
func ParseGS1(input string) (*Data, error) {
	if strings.TrimSpace(input) == "" {
		return nil, errors.New("пустая строка сканирования")
	}

	res := &Data{
		Raw:       input,
		AllFields: make(map[string]string),
	}

	// 1. Убираем стандартные AIM-префиксы сканеров (]d2 для DataMatrix, ]C1 для GS1-128, ]Q3 для QR)
	clean := strings.TrimSpace(input)
	for _, prefix := range []string{"]d2", "]C1", "]Q3", "]e0"} {
		if strings.HasPrefix(clean, prefix) {
			clean = strings.TrimPrefix(clean, prefix)
			break
		}
	}
	res.CleanRaw = clean

	// 2. Пошаговый разбор слева направо
	pos := 0
	n := len(clean)

	for pos < n {
		// Пропускаем разделители GS (\x1d), если они стоят перед следующим AI
		if clean[pos] == byte(gsSeparator) {
			pos++
			continue
		}

		rule, matched := matchAIRule(clean[pos:])
		if !matched {
			return nil, fmt.Errorf("неизвестный идентификатор GS1 на позиции %d: %q", pos, safeSlice(clean, pos, pos+6))
		}

		pos += len(rule.code)
		if pos >= n {
			return nil, fmt.Errorf("неожиданный конец строки после AI (%s)", rule.code)
		}

		var val string
		if rule.fixedLen > 0 {
			if pos+rule.fixedLen > n {
				return nil, fmt.Errorf("недостаточная длина для AI (%s): ожидалось %d символов", rule.code, rule.fixedLen)
			}
			val = clean[pos : pos+rule.fixedLen]
			pos += rule.fixedLen
		} else {
			// Поле переменной длины: читаем до символа GS (\x1d) или до конца строки
			end := pos
			for end < n && clean[end] != byte(gsSeparator) {
				end++
			}
			val = clean[pos:end]
			if len(val) == 0 {
				return nil, fmt.Errorf("пустое значение для AI (%s)", rule.code)
			}
			if rule.maxLen > 0 && len(val) > rule.maxLen {
				return nil, fmt.Errorf("превышена макс. длина (%d) для AI (%s): %d", rule.maxLen, rule.code, len(val))
			}
			pos = end
			if pos < n && clean[pos] == byte(gsSeparator) {
				pos++ // съедаем разделитель GS
			}
		}

		res.AllFields[rule.code] = val
		applyFieldToStruct(res, rule.code, val)
	}

	// 3. Формируем уникальный ключ экземпляра для контроля дублей в БД
	if res.GTIN != "" && res.Serial != "" {
		res.UniqueCIS = "01" + res.GTIN + "21" + res.Serial
	}

	return res, nil
}

func matchAIRule(s string) (aiRule, bool) {
	// Сначала проверяем более длинные AI (4 и 3 символа), затем 2 символа
	for _, length := range []int{4, 3, 2} {
		if len(s) < length {
			continue
		}
		prefix := s[:length]
		for _, rule := range gs1Dictionary {
			if rule.code == prefix {
				return rule, true
			}
		}
	}
	return aiRule{}, false
}

func applyFieldToStruct(res *Data, code, val string) {
	switch code {
	case "00":
		res.SSCC = val
	case "01":
		res.GTIN = val
		if strings.HasPrefix(val, "0") && len(val) == 14 {
			res.EAN13 = val[1:]
		}
	case "10":
		res.BatchLot = val
	case "11":
		if t, err := parseGS1Date(val); err == nil {
			res.ProdDate = &t
		}
	case "17":
		if t, err := parseGS1Date(val); err == nil {
			res.ExpiryDate = &t
		}
	case "21":
		res.Serial = val
	case "91":
		res.CryptoKey = val
		res.HasCrypto = true
	case "92", "93":
		res.CryptoSign = val
		res.HasCrypto = true
	}
}

// parseGS1Date парсит дату формата YYMMDD (по стандарту GS1 день "00" означает последний день месяца)
func parseGS1Date(yymmdd string) (time.Time, error) {
	if len(yymmdd) != 6 {
		return time.Time{}, errors.New("неверная длина даты")
	}
	yy := yymmdd[0:2]
	mm := yymmdd[2:4]
	dd := yymmdd[4:6]

	if dd == "00" {
		firstDay, err := time.Parse("060102", yy+mm+"01")
		if err != nil {
			return time.Time{}, err
		}
		return firstDay.AddDate(0, 1, -1), nil
	}
	return time.Parse("060102", yymmdd)
}

func safeSlice(s string, start, end int) string {
	if end > len(s) {
		end = len(s)
	}
	return s[start:end]
}
