package shortener

import (
	"time"

	"github.com/zaheershaikh936/go-url-shortener.git/src/cmd/features/schema"
	res_types "github.com/zaheershaikh936/go-url-shortener.git/src/cmd/features/shortener/utils/types"
	"github.com/zaheershaikh936/go-url-shortener.git/src/cmd/pkg/database"
)

func Insert_short_url(body *schema.Url) (*schema.Url, error) {
	result := database.DB.Create(&body); if result.Error != nil { return nil, result.Error}
	return body, nil
}

func Get_by_short_id(short_id string) (*res_types.Get_url_by_id_res, error) {
	var response res_types.Get_url_by_id_res
	result := database.DB.
		Model(&schema.Url{}).
		Select("short_id", "url", "expires_at", "deleted_at").
		Where("short_id = ?", short_id).
		Where("expires_at > ?", time.Now()).
		Take(&response); if result.Error != nil { return nil, result.Error}
	return &response, nil
}