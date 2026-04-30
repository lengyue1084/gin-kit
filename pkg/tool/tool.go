package tool

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
)

func Capitalize(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

func FileExists(filename string) (bool, error) {
	_, err := os.Stat(filename)
	if os.IsNotExist(err) {
		return false, err
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func Unique(slice []string) []string {
	keys := make(map[string]bool)
	list := []string{}
	for _, entry := range slice {
		if _, value := keys[entry]; !value {
			keys[entry] = true
			list = append(list, entry)
		}
	}
	return list
}

func PathExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func RemoveStringLastChar(str string) string {
	if len(str) > 0 {
		return str[:len(str)-1]
	}
	return str
}

func Copy(to, from interface{}) error {
	b, err := json.Marshal(from)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, to)
}

func CopyStruct(src, dst interface{}) {
	srcVal := reflect.ValueOf(src).Elem()
	dstVal := reflect.ValueOf(dst).Elem()
	for i := 0; i < srcVal.NumField(); i++ {
		value := srcVal.Field(i)
		name := srcVal.Type().Field(i).Name
		dstValueName := dstVal.FieldByName(name)
		if dstValueName.IsValid() == false {
			continue
		}
		dstValueName.Set(value)
	}
}

func MapToJson(param map[string]interface{}) (string, error) {
	dataType, err := json.Marshal(param)
	if err != nil {
		return "", err
	}
	return string(dataType), nil
}

func JsonToMap(str string) (map[string]interface{}, error) {
	var tempMap map[string]interface{}
	err := json.Unmarshal([]byte(str), &tempMap)
	if err != nil {
		return nil, err
	}
	return tempMap, nil
}

func MD5(str string) string {
	h := md5.New()
	h.Write([]byte(str))
	h.Write([]byte("pdCat"))
	return hex.EncodeToString(h.Sum(nil))
}

func IsExist(path string) bool {
	_, err := os.Stat(path)
	if err != nil {
		if os.IsExist(err) {
			return true
		}
		if os.IsNotExist(err) {
			return false
		}
		return false
	}
	return true
}

func WithPrefix(str, prefix string) string {
	if !strings.Contains(str, prefix) {
		str = prefix + str
	}
	return str
}

func RemovePrefix(str, prefix string) string {
	l := len(prefix)
	return string([]byte(str)[l:])
}

func DifferenceSet(sli1 []int64, sli2 []int64) []int64 {
	if sli1 == nil || len(sli1) == 0 {
		return sli2
	}
	sli3 := append(sli1, sli2...)
	var DiffIdsMap = make(map[int64]int64)
	for _, val := range sli3 {
		DiffIdsMap[val] = val
	}
	for key, val := range DiffIdsMap {
		for _, v := range sli1 {
			if val == v {
				delete(DiffIdsMap, key)
				break
			}
		}
	}
	var ids = make([]int64, 0, len(DiffIdsMap))
	for _, val := range DiffIdsMap {
		ids = append(ids, val)
	}
	return ids
}

func FileNameByUUid() (filename string) {
	filename = strconv.FormatInt(time.Now().Unix(), 10) + RandString() + uuid.NewString()
	return
}

func StringNameByUUidWithDate() (filename string) {
	filename = CurrentDateToString("YmdHis") + RandString() + uuid.NewString()
	return
}

func NewUUID() string {
	return uuid.NewString()
}

func RandInt() int {
	return rand.New(rand.NewSource(time.Now().UnixNano())).Intn(9999)
}

func RandString() string {
	return strconv.Itoa(RandInt())
}

func RandStringByLen(n int) string {
	return fmt.Sprintf("%06d", RandIntByLen(n))
}

func RandIntByLen(n int) int {
	var m = 1
	for n > 0 {
		m = m * 10
		n--
	}
	return rand.New(rand.NewSource(time.Now().UnixNano())).Intn(m - 1)
}

func RandStringWithLowercaseAndDigits(n int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	var seededRand = rand.New(rand.NewSource(time.Now().UnixNano()))
	if n <= 0 {
		return ""
	}
	b := make([]byte, n)
	for i := range b {
		b[i] = charset[seededRand.Intn(len(charset))]
	}
	return string(b)
}

func FirstNonEmpty(str1, str2 string) string {
	if str1 != "" {
		return str1
	}
	if str2 != "" {
		return str2
	}
	return ""
}

func UniqSlice[T comparable](ss ...[]T) []T {
	if len(ss) == 0 {
		return []T{}
	}
	size := 0
	for _, v := range ss {
		size += len(v)
	}

	if size == 0 {
		return []T{}
	}

	var (
		res   = make([]T, 0, size)
		exist = make(map[T]struct{}, size)
	)
	for _, s := range ss {
		for _, v := range s {
			if _, ok := exist[v]; ok {
				continue
			}
			exist[v] = struct{}{}
			res = append(res, v)
		}
	}
	return res
}

func Union[T comparable](ss ...[]T) []T {
	return UniqSlice[T](ss...)
}

func GetBool(m map[string]any, key string, defaultValue bool) bool {
	if m == nil {
		return defaultValue
	}
	v, ok := m[key]
	if !ok {
		return defaultValue
	}
	b, ok := v.(bool)
	if !ok {
		return defaultValue
	}
	return b
}

func GetString(m map[string]any, key string, defaultValue string) string {
	if m == nil {
		return defaultValue
	}
	v, ok := m[key]
	if !ok {
		return defaultValue
	}
	s, ok := v.(string)
	if !ok {
		return defaultValue
	}
	return s
}

func IsJson(data []byte) bool {
	data = bytes.TrimSpace(data)
	if len(data) <= 0 {
		return false
	}
	return json.Valid(data)
}

func CurrentDateToString(str string) string {
	now := time.Now()
	switch str {
	case "Y-m-d", "Y-M-D", "y-m-d":
		return now.Format("2006-01-02")
	case "Ymd", "YMD", "ymd":
		return now.Format("20060102")
	case "Y-m-d H:i:s":
		return now.Format("2006-01-02 15:04:05")
	case "YmdHis", "ymdhis":
		return now.Format("20060102150405")
	default:
		return now.Format("2006-01-02")
	}
}

func WriteFile(path, fileName string, content []byte) (name string, err error) {
	if path == "" {
		return "", fmt.Errorf("file path cannot be empty: path:%s", path)
	}
	path = filepath.Join(path, fileName)
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory %s: %w", dir, err)
	}
	err = os.WriteFile(path, content, 0644)
	if err != nil {
		return "", fmt.Errorf("failed to write file %s: %w", path, err)
	}
	return path, nil
}

func DateToString(t time.Time, str string) string {
	switch str {
	case "Y-m-d", "Y-M-D", "y-m-d":
		return t.Format("2006-01-02")
	case "Ymd", "YMD", "ymd":
		return t.Format("20060102")
	case "Y-m-d H:i:s":
		return t.Format("2006-01-02 15:04:05")
	case "YmdHis", "ymdhis":
		return t.Format("20060102150405")
	case "m/d h:i", "m/d H:i":
		return t.Format("01/02 15:04")
	default:
		return t.Format("2006-01-02")
	}
}

func DateStrToTimeStamp(dateStr, str string) (unix int64, err error) {
	cst, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return 0, err
	}
	CSTLayout := "2006-01-02 15:04:05"
	switch str {
	case "Y-m-d", "Y-M-D", "y-m-d":
		CSTLayout = "2006-01-02"
	case "Ymd", "YMD", "ymd":
		CSTLayout = "20060102"
	case "Y-m-d H:i:s":
		CSTLayout = "2006-01-02 15:04:05"
	case "YmdHis", "ymdhis":
		CSTLayout = "20060102150405"
	default:
		CSTLayout = "2006-01-02"
	}
	ts, err := time.ParseInLocation(CSTLayout, dateStr, cst)
	if err != nil {
		return 0, err
	}
	return ts.Unix(), nil
}

func ReadTxtFromFile(path string) (content string, err error) {
	contentByte, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(contentByte), nil
}

func RFC3339ToCSTLayout(value string) (string, error) {
	cst, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return "", err
	}
	const CSTLayout = "2006-01-02 15:04:05"
	ts, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return "", err
	}
	return ts.In(cst).Format(CSTLayout), nil
}

func DirExists(path string) bool {
	_, err := os.Stat(path)
	if err != nil {
		if os.IsExist(err) {
			return true
		}
		return false
	}
	return true
}

func SecondToHourMinuteSecondStr(second int64) string {
	h := int(math.Floor(float64(second / 3600)))
	m := int(math.Floor(float64((second % 3600) / 60)))
	s := int((second % 3600) % 60)
	return strconv.Itoa(h) + "h" + strconv.Itoa(m) + "m" + strconv.Itoa(s) + "s"
}

func DownLoad(dirBase string, url string, second int) (string, error) {
	fileBase := dirBase
	idx := strings.LastIndex(url, "/")
	if idx < 0 {
		fileBase += "/" + url
	} else {
		fileBase += url[idx+1:]
	}
	if second == 0 {
		second = 60
	}
	timeout := time.Duration(60 * time.Second)
	client := http.Client{
		Timeout: timeout,
	}
	v, err := client.Get(url)
	if err != nil {
		return url, err
	}
	defer v.Body.Close()
	content, err := io.ReadAll(v.Body)
	if err != nil {
		return url, err
	}
	err = os.WriteFile(fileBase, content, 0666)
	if err != nil {
		return url, err
	}
	return url, nil
}

func ToInterfaceSlice[T any](args []T) []any {
	if len(args) == 0 {
		return nil
	}
	result := make([]any, len(args))
	for i, arg := range args {
		result[i] = arg
	}
	return result
}
