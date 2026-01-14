package dataingest

type DataIngestProvider interface {
	GetAccessToken() (string, error)
}