package statement

import (
	"context"

	"github.com/nasrul21/stnemetats-knab/lib/eventbus"
)

type StatementService interface {
	UploadStatements(ctx context.Context, rawCsv interface{}) (err error, resp *UploadStatementsResponse)
}

type StatementServiceImpl struct {
	eventBus *eventbus.EventBus
}

func NewStatementService(eb *eventbus.EventBus) StatementService {
	return &StatementServiceImpl{
		eventBus: eb,
	}
}

// UploadStatements implements StatementService.
func (s *StatementServiceImpl) UploadStatements(ctx context.Context, rawCsv interface{}) (err error, resp *UploadStatementsResponse) {
	panic("unimplemented")
}
