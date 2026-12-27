package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"gorm.io/gorm"
	"jenken827.com/jenken827/homekeeper/internal/config"
	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/models"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

var locationHTTPClient = &http.Client{Timeout: 10 * time.Second}

// LocationPointGeocode 给一条位置点做逆地理编码，结果缓存回数据库。
//
// 只在“停留点/用户点开”时调用，不随轨迹点上传批量调用，避免无谓消耗高德配额。
func LocationPointGeocode(ctx context.Context, userId string, req *native.LocationPointGeocodeReq) (*native.LocationPointGeocodeRespData, *models.Err) {
	if req.GetId() == 0 {
		return nil, locationParamErr("缺少位置点 id")
	}
	row, err := db.LocationPointGet(req.GetId(), userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &models.Err{E: errors.New("位置点不存在"), C: native.RespCode_NOT_FOUND}
		}
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if row.Address != nil && strings.TrimSpace(*row.Address) != "" {
		return &native.LocationPointGeocodeRespData{
			Address:       row.Address,
			AddressSource: row.AddressSource,
			GeocodedAt:    timestampOf(row.GeocodedAt),
		}, nil
	}
	lat, lng := 0.0, 0.0
	if row.LatGcj02 != nil && row.LngGcj02 != nil {
		lat, lng = *row.LatGcj02, *row.LngGcj02
	} else if row.LatWgs84 != nil && row.LngWgs84 != nil {
		lat, lng = wgs84ToGCJ02(*row.LatWgs84, *row.LngWgs84)
	} else {
		return nil, &models.Err{E: errors.New("位置点缺少经纬度"), C: native.RespCode_PARAMS_ERROR}
	}
	cfg := config.GetConfig()
	key := strings.TrimSpace(cfg.Amap.WebServiceKey)
	if key == "" {
		return nil, &models.Err{E: errors.New("未配置高德 Web 服务 Key"), C: native.RespCode_INTERNAL_ERROR}
	}
	address, err := amapReverseGeocode(ctx, cfg.Amap.BaseURL, key, lat, lng)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_INTERNAL_ERROR}
	}
	now := time.Now()
	if err := db.LocationPointUpdateGeocode(req.GetId(), userId, address, "amap", now); err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return &native.LocationPointGeocodeRespData{
		Address:       &address,
		AddressSource: strPtrValue("amap"),
		GeocodedAt:    timestampOf(&now),
	}, nil
}

type amapRegeoResponse struct {
	Status    string `json:"status"`
	Info      string `json:"info"`
	Regeocode struct {
		FormattedAddress string `json:"formatted_address"`
	} `json:"regeocode"`
}

func amapReverseGeocode(ctx context.Context, baseURL, key string, lat, lng float64) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" {
		base = "https://restapi.amap.com"
	}
	u, err := url.Parse(base + "/v3/geocode/regeo")
	if err != nil {
		return "", errors.New("高德接口地址无效")
	}
	q := u.Query()
	q.Set("key", key)
	q.Set("location", fmt.Sprintf("%.6f,%.6f", lng, lat))
	q.Set("output", "JSON")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", errors.New("高德接口地址无效")
	}
	resp, err := locationHTTPClient.Do(req)
	if err != nil {
		// 不要把 err 直接拼进返回：*url.Error 的文本可能带完整 URL，其中含 key。
		return "", errors.New("高德逆地理编码请求失败")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("高德逆地理编码 HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("读取高德响应失败：%v", err)
	}
	var out amapRegeoResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return "", fmt.Errorf("高德响应解析失败：%v", err)
	}
	if out.Status != "1" {
		return "", fmt.Errorf("高德逆地理编码失败：%s", amapInfoText(out.Info))
	}
	address := strings.TrimSpace(out.Regeocode.FormattedAddress)
	if address == "" {
		return "", errors.New("高德没有返回地址")
	}
	return address, nil
}

func amapInfoText(info string) string {
	switch strings.TrimSpace(info) {
	case "INVALID_USER_KEY":
		return "Key 无效或类型不匹配"
	case "INVALID_USER_SCODE":
		return "Key 安全校验失败"
	case "DAILY_QUERY_OVER_LIMIT":
		return "今日配额已用完"
	case "USERKEY_PLAT_NOMATCH":
		return "Key 与服务平台不匹配"
	case "INSUFFICIENT_PRIVILEGES":
		return "Key 没有该接口权限"
	case "SERVICE_NOT_AVAILABLE":
		return "服务暂不可用"
	default:
		if strings.TrimSpace(info) == "" {
			return "未知错误"
		}
		return info
	}
}
