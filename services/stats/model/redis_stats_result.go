package model

type RedisStatsResult struct {
	Stats    []Stat
	Complete bool
}
