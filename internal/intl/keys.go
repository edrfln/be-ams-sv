package intl

type Key string

const (
	Required         Key = "required"
	Min              Key = "min"
	Max              Key = "max"
	OneOf            Key = "oneof"
	Invalid          Key = "invalid"
	ValidationFailed Key = "validation_failed"
	ArticleNotFound  Key = "article_not_found"
	InvalidID        Key = "invalid_id"
	InvalidLimit     Key = "invalid_limit"
	InvalidStatus    Key = "invalid_status"
	InvalidOffset    Key = "invalid_offset"
	InvalidJSON      Key = "invalid_json"
	BodyTooLarge     Key = "body_too_large"
	InternalError    Key = "internal_error"
)
