package database

import "github.com/google/wire"

var ProviderSet = wire.NewSet(
	NewMysqlClient,
	NewRedisClient,
	NewElasticsearchClient,
	NewMilvusClient,
	NewMinioClient,
	NewNsqProducer,
	NewData,
)
