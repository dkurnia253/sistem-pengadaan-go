package audit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"

	"github.com/jackc/pgx/v5"
)

type Entry struct {
	UserID     int64
	Action     string
	EntityType string
	EntityID   int64
	Reason     string
	Before     any
	After      any
}

type ipAddressKey struct{}

func WithRemoteAddress(ctx context.Context, remoteAddress string) context.Context {
	host, _, err := net.SplitHostPort(remoteAddress)
	if err != nil {
		host = strings.Trim(remoteAddress, "[]")
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return context.WithValue(ctx, ipAddressKey{}, "")
	}
	return context.WithValue(ctx, ipAddressKey{}, ip.String())
}

func RemoteAddress(ctx context.Context) string {
	ip, _ := ctx.Value(ipAddressKey{}).(string)
	return ip
}

func Record(ctx context.Context, tx pgx.Tx, entry Entry) error {
	if tx == nil {
		return errors.New("audit record requires an active transaction")
	}
	if strings.TrimSpace(entry.Action) == "" || strings.TrimSpace(entry.EntityType) == "" {
		return errors.New("audit action and entity type are required")
	}
	ip := RemoteAddress(ctx)
	if ip != "" && net.ParseIP(ip) == nil {
		return fmt.Errorf("invalid audit IP address")
	}
	before, err := marshalOptionalJSON(entry.Before)
	if err != nil {
		return fmt.Errorf("marshal audit before data: %w", err)
	}
	after, err := marshalOptionalJSON(entry.After)
	if err != nil {
		return fmt.Errorf("marshal audit after data: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO cdt.audit_log
			(user_id, action, entity_type, entity_id, reason, before_data, after_data, ip_address)
		VALUES
			(NULLIF($1, 0), $2, $3, NULLIF($4, 0), NULLIF($5, ''),
			 $6::jsonb, $7::jsonb, NULLIF($8, '')::inet)`,
		entry.UserID, entry.Action, entry.EntityType, entry.EntityID, entry.Reason, before, after, ip)
	if err != nil {
		return fmt.Errorf("insert audit log entry: %w", err)
	}
	return nil
}

func marshalOptionalJSON(value any) (any, error) {
	if value == nil {
		return nil, nil
	}
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return string(data), nil
}
