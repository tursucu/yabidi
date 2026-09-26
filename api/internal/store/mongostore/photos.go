package mongostore

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Profil fotoğrafları (userPhotos): kullanıcı başına tek belge, _id = kullanıcı.
// Resim sunucunun kodladığı kare JPEG'dir (internal/photo, en çok ~100 KB);
// kullanıcı kaydı sık okunduğu için resim ayrı koleksiyonda durur.

func photoValidators() map[string]bson.M {
	return map[string]bson.M{
		colPhotos: {
			"bsonType": "object",
			"required": bson.A{"_id", "source", "updatedAt"},
			"properties": bson.M{
				"_id":         bson.M{"bsonType": "objectId"},
				"data":        bson.M{"bsonType": "binData"},
				"contentType": bson.M{"enum": bson.A{"image/jpeg"}},
				"version":     bson.M{"bsonType": "string", "maxLength": 64},
				"source":      bson.M{"enum": bson.A{store.PhotoSourceGoogle, store.PhotoSourceUser}},
				"sourceKey":   bson.M{"bsonType": "string", "maxLength": 64},
				"updatedAt":   bson.M{"bsonType": "date"},
			},
		},
	}
}

func (s *Store) Photo(ctx context.Context, userID store.ID, withData bool) (store.Photo, error) {
	opts := options.FindOne()
	if !withData {
		opts.SetProjection(bson.D{{Key: "data", Value: 0}})
	}
	var p store.Photo
	err := s.photos.FindOne(ctx, bson.D{{Key: "_id", Value: userID}}, opts).Decode(&p)
	return p, notFound(err)
}

func (s *Store) PutPhoto(ctx context.Context, p store.Photo) (bool, error) {
	if p.Version == "" {
		p.Version = store.PhotoVersion(p.Data)
	}
	p.UpdatedAt = p.UpdatedAt.UTC().Truncate(time.Millisecond)
	filter := bson.D{{Key: "_id", Value: p.UserID}}
	if p.Source == store.PhotoSourceGoogle {
		// Kullanıcının seçimi (yüklediği ya da kaldırdığı fotoğraf) ezilmez: belge varsa ve
		// kaynağı user ise koşul tutmaz, upsert aynı _id'yi eklemeye çalışır ve reddedilir.
		filter = append(filter, bson.E{Key: "source", Value: store.PhotoSourceGoogle})
	}
	opts := options.Replace().SetUpsert(true)
	_, err := s.photos.ReplaceOne(ctx, filter, p, opts)
	if mongo.IsDuplicateKeyError(err) {
		if p.Source == store.PhotoSourceGoogle {
			return false, nil
		}
		// Eşzamanlı ilk yazma: diğer istek belgeyi açtı, tekrar dene.
		_, err = s.photos.ReplaceOne(ctx, filter, p, opts)
	}
	return err == nil, err
}

func (s *Store) RemovePhoto(ctx context.Context, userID store.ID, now time.Time) error {
	p := store.Photo{UserID: userID, Source: store.PhotoSourceUser, UpdatedAt: now.UTC().Truncate(time.Millisecond)}
	filter := bson.D{{Key: "_id", Value: userID}}
	opts := options.Replace().SetUpsert(true)
	_, err := s.photos.ReplaceOne(ctx, filter, p, opts)
	if mongo.IsDuplicateKeyError(err) {
		_, err = s.photos.ReplaceOne(ctx, filter, p, opts)
	}
	return err
}
