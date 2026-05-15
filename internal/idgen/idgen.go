package idgen

import (
	"fmt"
	"sync"

	"github.com/bwmarrin/snowflake"
	"github.com/google/uuid"
)

type IDType int

const (
	IDTypeUUID IDType = iota
	IDTypeSnowflake
)

var (
	snowflakeNode *snowflake.Node
	snowflakeOnce sync.Once
)

func InitSnowflake(nodeID int64) error {
	var err error
	snowflakeOnce.Do(func() {
		snowflakeNode, err = snowflake.NewNode(nodeID)
	})
	return err
}

func NewUUID() string {
	return uuid.Must(uuid.NewV7()).String()
}

func NewSnowflakeID() int64 {
	if snowflakeNode == nil {
		panic("snowflake node not initialized, call InitSnowflake first")
	}
	return snowflakeNode.Generate().Int64()
}

func NewSnowflakeIDString() string {
	return fmt.Sprintf("%d", NewSnowflakeID())
}

func GenerateID(idType IDType) string {
	switch idType {
	case IDTypeUUID:
		return NewUUID()
	case IDTypeSnowflake:
		return NewSnowflakeIDString()
	default:
		return NewUUID()
	}
}

func GenerateIDInt64(idType IDType) int64 {
	switch idType {
	case IDTypeSnowflake:
		return NewSnowflakeID()
	default:
		return 0
	}
}
