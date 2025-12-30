package helper

import "strings"

func Get_url_id(input_string string) string {
	var id string
	if strings.HasPrefix(input_string, "http://") || strings.HasPrefix(input_string, "https://") {
		id = strings.Split(input_string, "/")[3]
	} else {
		id = input_string
	}
	return id
}