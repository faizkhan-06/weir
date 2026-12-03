package idgen

import (
	"fmt"
	"sync"

	"github.com/bwmarrin/snowflake"
)

var (
	node *snowflake.Node
	once sync.Once
)

func Init(nodeID int64) error {
	var initErr error
	once.Do(func() {
		var err error
		node, err = snowflake.NewNode(nodeID)
		if err != nil {
			initErr = fmt.Errorf("init snowflake node: %w", err)
		}
	})
	return initErr
}

func NextID() int64 {
	if node == nil {
		_ = Init(1)
	}
	return node.Generate().Int64()
}
