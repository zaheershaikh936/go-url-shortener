package helper

import "math/rand"

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func Create__short_url(length int) string {
	var short_url string;
	for i := 0; i <= length; i++ {
		short_url += string(charset[rand.Intn(len(charset))])
	}  
	return short_url
}
