package iface

import (
	"encoding/json"
	"errors"
	"strconv"

	"github.com/storious/gopkg/util/number"
)

// ToString
// float number such as 3.0 will be transformed to 3, "3"
// not number or string type variable will be transformed to JSON style string
func ToString(value any) string {
	var key string
	if value == nil {
		return key
	}
	switch val := value.(type) {
	case string:
		key = val
	case float64:
		key = strconv.FormatFloat(val, 'f', -1, 64)
	case float32:
		key = strconv.FormatFloat(float64(val), 'f', -1, 64)
	case int:
		key = strconv.Itoa(val)
	case uint:
		key = strconv.Itoa(int(val))
	case int8:
		key = strconv.Itoa(int(val))
	case uint8:
		key = strconv.Itoa(int(val))
	case int16:
		key = strconv.Itoa(int(val))
	case uint16:
		key = strconv.Itoa(int(val))
	case int32:
		key = strconv.Itoa(int(val))
	case uint32:
		key = strconv.Itoa(int(val))
	case int64:
		key = strconv.FormatInt(val, 10)
	case uint64:
		key = strconv.FormatUint(val, 10)
	case []byte:
		key = string(value.([]byte))
	default:
		newValue, _ := json.Marshal(val)
		key = string(newValue)
	}
	return key
}

func ToInt(value any) (int, error) {
	switch val := value.(type) {
	case int:
		return value.(int), nil
	case float64:
		return int(val), nil
	case string:
		return strconv.Atoi(val)
	}
	return 0, errors.New("value error")
}

func ToInt64(value any) (int64, error) {
	switch val := value.(type) {
	case int:
		return int64(val), nil
	case int32:
		return int64(val), nil
	case int64:
		return val, nil
	case float64:
		return int64(val), nil
	case float32:
		return int64(val), nil
	case string:
		return number.StrToInt64(val), nil
	case json.Number:
		return val.Int64()
	}
	return 0, errors.New("value error")
}

func ToInt32(value any) (int32, error) {
	switch val := value.(type) {
	case int:
		return int32(val), nil
	case int32:
		return val, nil
	case int64:
		return int32(val), nil
	case float64:
		return int32(val), nil
	case float32:
		return int32(val), nil
	case string:
		res, err := strconv.ParseInt(val, 10, 32)
		if err != nil {
			return 0, err
		}
		return int32(res), nil
	}
	return 0, errors.New("value error")
}

func ToFloat(value any) (float64, error) {
	switch val := value.(type) {
	case float64:
		return val, nil
	case int:
		return float64(val), nil
	case string:
		return strconv.ParseFloat(val, 64)
	}
	return 0, errors.New("value error")
}

func TryToInt(value any) int {
	if value == nil {
		return 0
	}
	switch val := value.(type) {
	case int:
		return val
	case int32:
		return int(val)
	case int64:
		return int(val)
	case float64:
		iValue := int(val)
		if float64(iValue) == val {
			return iValue
		}
	case float32:
		iValue := int(val)
		if float32(iValue) == val {
			return iValue
		}
	case string:
		iValue, _ := strconv.Atoi(value.(string))
		return iValue
	}
	return 0
}
