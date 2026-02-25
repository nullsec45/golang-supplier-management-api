package utility

import (
	"supplier-management/dto"
	"database/sql"
	"encoding/json"
)

func ToString(ns sql.NullString) string {
    if ns.Valid {
        return ns.String
    }
    return ""
}




func ToTimePtr(nt sql.NullTime) *dto.FlexibleTime {
	if !nt.Valid {
		return nil
	}
	ft := dto.FlexibleTime{}
	ft.Time = nt.Time.UTC()
	return &ft
}





func nstr(p *string) sql.NullString {
	if p == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *p, Valid: true}
}


func nint16(p *int16) sql.NullInt16 {
	if p == nil {
		return sql.NullInt16{}
	}
	return sql.NullInt16{Int16: *p, Valid: true}
}

func ToSqlNullTime(ft *dto.FlexibleTime) sql.NullTime {
	if ft == nil || ft.Time.IsZero() {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: ft.Time.UTC(), Valid: true}
}

func nfloat32(p *float32) sql.NullFloat64 {
	if p == nil {
		return sql.NullFloat64{}
	}
	return sql.NullFloat64{Float64: float64(*p), Valid: true}
}

func ToJson(m map[string]any) json.RawMessage {
	if len(m) == 0 {
		return nil
	}
	b, _ := json.Marshal(m)
	return json.RawMessage(b)
}


func FirstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
func PtrToString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
func PtrToInt(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}