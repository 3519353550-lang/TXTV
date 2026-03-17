package request

type VideoPublishRequest struct {
	VideoId int64 `json:"video_id"`
	Status  int64 `json:"status"`
}
