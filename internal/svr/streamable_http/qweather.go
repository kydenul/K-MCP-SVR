package streamblehttp

import (
	"context"
	"crypto/md5" //nolint:gosec
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bytedance/sonic"
	"github.com/kydenul/log"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cast"
	"github.com/spf13/viper"
)

const (
	weatherAPIURL = "https://restapi.amap.com/v3/weather/weatherInfo"
	geoCodeAPIURL = "https://restapi.amap.com/v3/geocode/geo"

	outputFormat = "JSON" // JSON / XML
	extensions   = "base" // base:返回实况天气, all:返回预报天气

	// geoCodeStatusFail = "0"
	StatusSucc = "1"
)

var cfg *QWeatherConfig

func init() {
	// Load config for keys
	v := viper.New()
	v.SetConfigFile(filepath.Join(".", "config", "cfg.yaml"))

	if err := v.ReadInConfig(); err != nil {
		panic(err)
	}

	cfg = new(QWeatherConfig)

	if err := v.UnmarshalKey("keys.qweather", cfg); err != nil {
		panic(err)
	}
}

type QWeatherConfig struct {
	AMapWebKey        string `mapstructure:"amap_web_key"`
	AMapWebPrivateKey string `mapstructure:"amap_web_private_key"`
}

type QWeatherParams struct {
	Type    string `json:"type,omitempty"` // object
	Address string `json:"address"`        // 待查询的地址
}

func QWeather(
	ctx context.Context,
	req *mcp.CallToolRequest,
	param *QWeatherParams,
) (*mcp.CallToolResult, any, error) {
	_ = ctx
	log.Debugf("%+v\n%+v", *param, *req)

	winfo, err := Weather(param.Address)
	if err != nil {
		log.Errorf("Weather failed: %v\n", err)
		return nil, nil, err
	}

	live := winfo.Lives[0]
	log.Infof("Weather: %+v\n", live)

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("%s省（市）%s 天气: %s 温度: %s 湿度: %s",
					live.Province,
					live.City,
					live.Weather,
					live.Temperature,
					live.Humidity,
				),
			},
		},

		StructuredContent: winfo,
	}, nil, nil
}

/*
	{
	  "status": "1",
	  "count": "1",
	  "info": "OK",
	  "infocode": "10000",
	  "lives": [
	    {
	      "province": "北京",
	      "city": "东城区",
	      "adcode": "110101",
	      "weather": "阴",
	      "temperature": "25",
	      "winddirection": "南",
	      "windpower": "≤3",
	      "humidity": "27",
	      "reporttime": "2025-09-18 16:33:39",
	      "temperature_float": "25.0",
	      "humidity_float": "27.0"
	    }
	  ]
	}
*/
type QWeatherInfo struct {
	Status   string `json:"status"`
	Count    string `json:"count"`
	Info     string `json:"info"`
	Infocode string `json:"infocode"`

	Lives []struct {
		Province      string `json:"province"` // 省
		City          string `json:"city"`     // 市
		Adcode        string `json:"adcode"`
		Weather       string `json:"weather"`       // 天气
		Temperature   string `json:"temperature"`   // 温度
		Winddirection string `json:"winddirection"` // 风向
		Windpower     string `json:"windpower"`     // 风力
		Humidity      string `json:"humidity"`      // 湿度
		Reporttime    string `json:"reporttime"`    // 报告时间

		TemperatureFloat string `json:"temperature_float"`
		HumidityFloat    string `json:"humidity_float"`
	} `json:"lives,omitempty"`
}

/*
	{
	  "status": "1",
	  "info": "OK",
	  "infocode": "10000",
	  "count": "1",
	  "geocodes": [
	    {
	      "formatted_address": "上海市",
	      "country": "中国",
	      "province": "上海市",
	      "citycode": "021",
	      "city": "上海市",
	      "district": [],
	      "township": [],
	      "neighborhood": {
	        "name": [],
	        "type": []
	      },
	      "building": {
	        "name": [],
	        "type": []
	      },
	      "adcode": "310000",
	      "street": [],
	      "number": [],
	      "location": "121.473667,31.230525",
	      "level": "省"
	    }
	  ]
	}
*/
type GeoCodeInfo struct {
	Status   string `json:"status"` // 0 - fail, 1 - succ
	Info     string `json:"info"`
	Infocode string `json:"infocode"`
	Count    string `json:"count"`
	Geocodes []struct {
		FormattedAddress string `json:"formatted_address"`
		Country          string `json:"country"`
		Province         string `json:"province"`
		Citycode         string `json:"citycode"`
		City             string `json:"city"`
		Adcode           string `json:"adcode"`
		Location         string `json:"location"`
		Level            string `json:"level"`
	} `json:"geocodes,omitempty"`
}

func Weather(addr string) (*QWeatherInfo, error) {
	if addr == "" {
		return nil, errors.New("addr is empty")
	}

	// Get the city code
	geoInfo, err := GeoCode(addr)
	if err != nil || geoInfo == nil || geoInfo.Status != StatusSucc {
		log.Errorf("GeoCode failed: %v\n", err)
		return nil, err
	}

	// 检查是否获取到了地理编码数据
	if len(geoInfo.Geocodes) == 0 {
		return nil, fmt.Errorf("not found geocodes for address: %s", addr)
	}

	// 使用第一个地理编码结果的 adcode 作为城市代码
	cityCode := geoInfo.Geocodes[0].Adcode
	log.Info("Use city code: %s (From address: %s)",
		cityCode, geoInfo.Geocodes[0].FormattedAddress)

	// Build the parameter
	params := map[string]string{
		"city":       cityCode,
		"key":        cfg.AMapWebKey,
		"extensions": extensions,
		"output":     outputFormat,
	}

	// Calculate the signature
	sig := generateSignature(params, cfg.AMapWebPrivateKey)
	// Build the final request URL, with correct parameter encoding
	finalURL, _ := url.Parse(weatherAPIURL)
	query := finalURL.Query()
	for k, v := range params {
		query.Set(k, v)
	}

	// append signature
	query.Set("sig", sig)
	finalURL.RawQuery = query.Encode()

	log.Info("URL: %s\n\n", finalURL.String())

	// HTTP GET
	resp, err := http.Get(finalURL.String())
	if err != nil {
		log.Errorf("HTTP query failed: %v\n", err)
		return nil, err
	}
	defer resp.Body.Close()

	// Read the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Errorf("Read response failed: %v\n", err)
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		log.Errorf("HTTP status code: %d\n", resp.StatusCode)
		return nil, fmt.Errorf("HTTP status code: %d", resp.StatusCode)
	}

	info := &QWeatherInfo{}
	if err := sonic.Unmarshal(body, info); err != nil {
		log.Errorf("Unmarshal failed: %v\n", err)
		log.Errorf("Raw response: %s", cast.ToString(body))
		return nil, err
	}

	if info.Status != StatusSucc {
		log.Errorf("API returned fail: %s, %s, %s", info.Status, info.Info, info.Infocode)
		return nil, fmt.Errorf("API Returned Fail, Status: %s, Info: %s, InfoCode: %s",
			info.Status, info.Info, info.Infocode)
	}

	if len(info.Lives) <= 0 {
		log.Errorf("Lives not found in response")
		return nil, errors.New("live not found in response")
	}

	return info, nil
}

// GeoCode returns the latitude and longitude for a given address
//
//	addr: 国家、省份、城市、区县、城镇、乡村、街道、门牌号码、屋邨、大厦
func GeoCode(addr string) (*GeoCodeInfo, error) {
	params := map[string]string{
		"address": addr,
		"key":     cfg.AMapWebKey,
		"output":  outputFormat,
	}

	// Build the final request URL, with correct parameter encoding
	finalURL, _ := url.Parse(geoCodeAPIURL)
	query := finalURL.Query()
	for k, v := range params {
		query.Set(k, v)
	}

	// Calculate and append  the signature
	query.Set("sig", generateSignature(params, cfg.AMapWebPrivateKey))
	finalURL.RawQuery = query.Encode()

	log.Info("URL: %s\n\n", finalURL.String())

	// HTTP GET
	resp, err := http.Get(finalURL.String())
	if err != nil {
		log.Errorf("HTTP query failed: %v\n", err)
		return nil, err
	}
	defer resp.Body.Close()

	// Read the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Errorf("Read response failed: %v\n", err)
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		log.Errorf("HTTP status code: %d\n", resp.StatusCode)
		return nil, fmt.Errorf("HTTP status code: %d", resp.StatusCode)
	}

	log.Info(cast.ToString(body))

	info := &GeoCodeInfo{}
	if err := sonic.Unmarshal(body, info); err != nil {
		log.Errorf("Unmarshal failed: %v\n", err)
		return nil, err
	}

	return info, nil
}

// generateSignature returns the digital signature for 高德API
func generateSignature(params map[string]string, privateKey string) string {
	// 1. 获取所有参数的key
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}

	// 2. 对key进行字典序排序
	sort.Strings(keys)

	// 3. 拼接成"key1=value1&key2=value2"的形式
	queryParts := make([]string, 0, len(keys))
	for _, k := range keys {
		queryParts = append(queryParts, fmt.Sprintf("%s=%s", k, params[k]))
	}
	queryString := strings.Join(queryParts, "&")

	// 4. 将私钥拼接到最后
	stringToSign := queryString + privateKey

	// 5. 计算MD5并返回32位小写结果
	h := md5.New() //nolint:gosec
	h.Write([]byte(stringToSign))
	return hex.EncodeToString(h.Sum(nil))
}
