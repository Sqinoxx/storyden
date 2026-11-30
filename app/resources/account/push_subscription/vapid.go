package push_subscription

import (
	"context"
	stdsql "database/sql"
	"encoding/json"
	"errors"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"

	"github.com/Southclaws/storyden/internal/config"
	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/infrastructure/endec/secretbox"
)

const vapidSettingKey = "push_vapid_keys"

var ErrUndecryptable = errors.New("stored vapid private key cannot be decrypted with the current JWT_SECRET")

type VAPIDKeys struct {
	PublicKey  string
	PrivateKey string
}

type storedVAPID struct {
	PublicKey  string `json:"public_key"`
	PrivateKey string `json:"private_key"`
	Encrypted  bool   `json:"encrypted"`
}

type KeyStore struct {
	db     *ent.Client
	secret []byte
}

func NewKeyStore(db *ent.Client, cfg config.Config) *KeyStore {
	return &KeyStore{db: db, secret: cfg.JWTSecret}
}

func (k *KeyStore) Load(ctx context.Context) (*VAPIDKeys, bool, error) {
	row, err := k.db.Setting.Get(ctx, vapidSettingKey)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, false, nil
		}
		return nil, false, fault.Wrap(err, fctx.With(ctx))
	}

	var s storedVAPID
	if err := json.Unmarshal([]byte(row.Value), &s); err != nil {
		return nil, false, fault.Wrap(err, fctx.With(ctx))
	}

	priv := s.PrivateKey
	if s.Encrypted {
		priv, err = secretbox.Decrypt(k.secret, s.PrivateKey)
		if err != nil {
			return nil, false, fault.Wrap(errors.Join(ErrUndecryptable, err), fctx.With(ctx))
		}
	}

	return &VAPIDKeys{PublicKey: s.PublicKey, PrivateKey: priv}, true, nil
}

func (k *KeyStore) Store(ctx context.Context, keys VAPIDKeys) error {
	b, err := k.encode(keys)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	err = k.db.Setting.Create().
		SetID(vapidSettingKey).
		SetValue(b).
		OnConflictColumns("id").
		DoNothing().
		Exec(ctx)
	if err != nil && !errors.Is(err, stdsql.ErrNoRows) {
		return fault.Wrap(err, fctx.With(ctx))
	}

	return nil
}

func (k *KeyStore) Replace(ctx context.Context, keys VAPIDKeys) error {
	b, err := k.encode(keys)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	err = k.db.Setting.Create().
		SetID(vapidSettingKey).
		SetValue(b).
		OnConflictColumns("id").
		UpdateNewValues().
		Exec(ctx)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	return nil
}

func (k *KeyStore) encode(keys VAPIDKeys) (string, error) {
	s := storedVAPID{PublicKey: keys.PublicKey, PrivateKey: keys.PrivateKey}
	if len(k.secret) > 0 {
		enc, err := secretbox.Encrypt(k.secret, keys.PrivateKey)
		if err != nil {
			return "", err
		}
		s.PrivateKey = enc
		s.Encrypted = true
	}

	b, err := json.Marshal(s)
	if err != nil {
		return "", err
	}

	return string(b), nil
}
