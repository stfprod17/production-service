package logging

import (
	"context"
	"github.com/sirupsen/logrus"
	base "production_service/pkg/logging"
)

type Field = logrus.Fields

func StringField(k, v string) Field           { return Field{k: v} }
func IntField(k string, v int) Field          { return Field{k: v} }
func BoolField(k string, v bool) Field        { return Field{k: v} }
func StringsField(k string, v []string) Field { return Field{k: v} }
func ErrorField(err error) Field              { return Field{"error": err} }

type ContextLogger struct{ entry *logrus.Entry }

func L(ctx context.Context) *logrus.Entry { return logrus.NewEntry(logrus.New()).WithContext(ctx) }
func WithFields(ctx context.Context, fields ...Field) *logrus.Entry {
	merged := logrus.Fields{}
	for _, f := range fields {
		for k, v := range f {
			merged[k] = v
		}
	}
	return L(ctx).WithFields(merged)
}

var _ base.Logger
