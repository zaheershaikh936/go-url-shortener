package helper

import "time"

func Get_expire_date(days int) time.Time {
	return time.Now().Add(time.Duration(days) * time.Hour * 24)
}