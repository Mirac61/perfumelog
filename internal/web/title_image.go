package web

import (
	"context"
	"fmt"
	"perfumelog/internal/perfume"
	"time"
)

// saveTitleImage copies the picture of a Fragella hit once. The client refuses any other host.
func (s *Server) saveTitleImage(ctx context.Context, userID, perfumeID int64, address string) error {
	client := s.lookup.fragellaFor(userID)
	if client == nil {
		return fmt.Errorf("download title image: no Fragella client")
	}
	data, err := client.DownloadImage(ctx, address)
	if err != nil {
		return err
	}
	fileName, err := s.photos.SaveSource(data)
	if err != nil {
		return fmt.Errorf("save title image: %w", err)
	}

	_, err = s.perfumes.AddPhoto(ctx, userID, perfumeID, perfume.Photo{
		FileName:  fileName,
		Origin:    perfume.PhotoOriginSource,
		CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		_ = s.photos.Remove(fileName)
		return fmt.Errorf("add title image: %w", err)
	}
	return nil
}
