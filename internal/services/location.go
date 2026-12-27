package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/models"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

const (
	maxLocationBatch         = 200
	defaultLocationPageSize  = 500
	maxLocationPageSize      = 5000
	defaultLocationRangeDays = 7
)

// LocationPointUpload 批量上传位置点（幂等）
//
// 原始 WGS-84 由系统定位提供；GCJ-02 在服务端统一换算，避免客户端混入两套坐标系。
func LocationPointUpload(ctx context.Context, userId string, req *native.LocationPointUploadReq) (int32, int32, *models.Err) {
	if len(req.GetPoints()) == 0 {
		return 0, 0, nil
	}
	if len(req.GetPoints()) > maxLocationBatch {
		return 0, 0, locationParamErr(fmt.Sprintf("一次最多上传 %d 个位置点", maxLocationBatch))
	}
	rows := make([]*entity.LocationPointORM, 0, len(req.GetPoints()))
	for i, in := range req.GetPoints() {
		row, err := buildLocationPoint(userId, in)
		if err != nil {
			return 0, 0, locationParamErr(fmt.Sprintf("第 %d 个位置点：%v", i+1, err))
		}
		rows = append(rows, row)
	}
	accepted, skipped, err := db.LocationPointCreateBatch(rows)
	if err != nil {
		return 0, 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return accepted, skipped, nil
}

// LocationPointListView 按时间区间列出位置点（最新在前）
func LocationPointListView(ctx context.Context, userId string, req *native.LocationPointListReq) ([]*native.LocationPointView, int32, *models.Err) {
	page, pageSize := normalizeLocationPage(req.GetPage(), req.GetPageSize())
	deviceID := strings.TrimSpace(req.GetDeviceId())
	if len(deviceID) > 128 {
		return nil, 0, locationParamErr("设备 ID 太长")
	}
	now := time.Now()
	start := timestampTime(req.RangeStart)
	end := timestampTime(req.RangeEnd)
	if start == nil && end == nil {
		s := now.AddDate(0, 0, -defaultLocationRangeDays)
		start, end = &s, &now
	}
	if start == nil && end != nil {
		s := end.AddDate(0, 0, -defaultLocationRangeDays)
		start = &s
	}
	if end == nil {
		end = &now
	}
	if end.Before(*start) {
		return nil, 0, locationParamErr("结束时间不能早于开始时间")
	}
	rows, total, err := db.LocationPointList(db.LocationPointFilter{
		UserId:   userId,
		DeviceId: deviceID,
		Start:    start,
		End:      end,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	views := make([]*native.LocationPointView, 0, len(rows))
	for i := range rows {
		views = append(views, buildLocationPointView(&rows[i]))
	}
	return views, int32(total), nil
}

func buildLocationPoint(userId string, in *native.LocationPointInput) (*entity.LocationPointORM, error) {
	if in == nil {
		return nil, errors.New("不能为空")
	}
	clientID := strings.TrimSpace(in.GetClientPointId())
	if clientID == "" {
		return nil, errors.New("缺少 client_point_id")
	}
	if len(clientID) > 128 {
		return nil, errors.New("client_point_id 太长")
	}
	deviceID := strings.TrimSpace(in.GetDeviceId())
	if deviceID == "" {
		return nil, errors.New("缺少 device_id")
	}
	if len(deviceID) > 128 {
		return nil, errors.New("device_id 太长")
	}
	captured := timestampTime(in.CapturedAt)
	if captured == nil {
		return nil, errors.New("缺少 captured_at")
	}
	if in.LatWgs84 == nil || in.LngWgs84 == nil {
		return nil, errors.New("缺少 WGS-84 经纬度")
	}
	lat, lng := in.GetLatWgs84(), in.GetLngWgs84()
	if !finite(lat) || !finite(lng) || lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return nil, errors.New("WGS-84 经纬度超出范围")
	}
	for _, v := range []*float64{in.AccuracyM, in.AltitudeM, in.SpeedMps, in.HeadingDeg} {
		if v != nil && !finite(*v) {
			return nil, errors.New("数值不是有效数字")
		}
	}
	if in.AccuracyM != nil && in.GetAccuracyM() < 0 {
		return nil, errors.New("精度不能为负数")
	}
	if in.SpeedMps != nil && in.GetSpeedMps() < 0 {
		return nil, errors.New("速度不能为负数")
	}
	if in.HeadingDeg != nil && (in.GetHeadingDeg() < 0 || in.GetHeadingDeg() > 360) {
		return nil, errors.New("方向应在 0 到 360 之间")
	}
	source := strings.TrimSpace(in.GetSource())
	if source == "" {
		source = "unknown"
	}
	if len(source) > 32 {
		return nil, errors.New("source 太长")
	}
	gcjLat, gcjLng := wgs84ToGCJ02(lat, lng)
	row := &entity.LocationPointORM{
		UserId:        strPtrValue(userId),
		DeviceId:      strPtrValue(deviceID),
		ClientPointId: strPtrValue(clientID),
		CapturedAt:    captured,
		LatWgs84:      &lat,
		LngWgs84:      &lng,
		LatGcj02:      &gcjLat,
		LngGcj02:      &gcjLng,
		Source:        strPtrValue(source),
	}
	if in.AccuracyM != nil {
		v := in.GetAccuracyM()
		row.AccuracyM = &v
	}
	if in.AltitudeM != nil {
		v := in.GetAltitudeM()
		row.AltitudeM = &v
	}
	if in.SpeedMps != nil {
		v := in.GetSpeedMps()
		row.SpeedMps = &v
	}
	if in.HeadingDeg != nil {
		v := in.GetHeadingDeg()
		row.HeadingDeg = &v
	}
	return row, nil
}

func buildLocationPointView(row *entity.LocationPointORM) *native.LocationPointView {
	return &native.LocationPointView{
		Id:            row.Id,
		DeviceId:      row.DeviceId,
		ClientPointId: row.ClientPointId,
		CapturedAt:    timestampOf(row.CapturedAt),
		LatWgs84:      row.LatWgs84,
		LngWgs84:      row.LngWgs84,
		LatGcj02:      row.LatGcj02,
		LngGcj02:      row.LngGcj02,
		AccuracyM:     row.AccuracyM,
		AltitudeM:     row.AltitudeM,
		SpeedMps:      row.SpeedMps,
		HeadingDeg:    row.HeadingDeg,
		Source:        row.Source,
		Address:       row.Address,
		AddressSource: row.AddressSource,
		GeocodedAt:    timestampOf(row.GeocodedAt),
	}
}

func normalizeLocationPage(page, pageSize int32) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = defaultLocationPageSize
	}
	if pageSize > maxLocationPageSize {
		pageSize = maxLocationPageSize
	}
	return int(page), int(pageSize)
}

func locationParamErr(msg string) *models.Err {
	return &models.Err{E: errors.New(msg), C: native.RespCode_PARAMS_ERROR}
}

func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
