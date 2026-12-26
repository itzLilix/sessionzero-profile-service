package usecase

import (
	"context"
	"errors"
	"fmt"
	"mime/multipart"

	"github.com/itzLilix/sessionzero-profile-service/internal/infrastructure"
	"github.com/itzLilix/sessionzero-shared/dtos"
	"github.com/itzLilix/sessionzero-shared/images"
	"github.com/itzLilix/sessionzero-shared/validation"
)

type usersUsecase struct {
	repo   UsersRepository
	images ImageUploader
}

type UpdateProfileInput struct {
	Username    *string     `json:"username"`
	DisplayName *string     `json:"displayName"`
	Bio         *string     `json:"bio"`
	Links       []dtos.Link `json:"links"`
}

func NewUsersUsecase(repo UsersRepository, images ImageUploader) *usersUsecase {
	return &usersUsecase{repo: repo, images: images}
}

func (s *usersUsecase) isFollowing(ctx context.Context, viewer *Viewer, targetID string) (bool, error) {
    if !viewer.IsAuthenticated() || viewer.Is(targetID) {
        return false, nil
    }
    return s.repo.IsFollowing(ctx, viewer.UserID, targetID)
}

func (s *usersUsecase) GetPublicProfile(ctx context.Context, viewer *Viewer, username string) (*dtos.PublicProfileData, error) {
	user, err := s.repo.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, mapRepoErr("get public profile", err)
	}

	profile := mapUserToPublicProfile(user)
	if profile == nil {
		return nil, fmt.Errorf("get public profile: profile is nil")
	}

	(*profile).IsFollowed, err = s.isFollowing(ctx, viewer, user.ID)
	if err != nil {
		return nil, fmt.Errorf("get public profile: %w", err)
	}

	return profile, nil
}

func (s *usersUsecase) GetPrivateProfile(ctx context.Context, viewer *Viewer) (*dtos.PrivateProfileData, error) {
	user, err := s.repo.GetUserByID(ctx, viewer.UserID)
	if err != nil {
		return nil, mapRepoErr("get private profile", err)
	}
	return mapUserToPrivateProfile(user), nil
}

func (s *usersUsecase) UpdateProfile(ctx context.Context, viewer *Viewer, input *UpdateProfileInput) (*dtos.PrivateProfileData, error) {
	var errs []error
	if input.Username != nil {
		errs = append(errs, validateUsername(*input.Username))
	}
	if input.DisplayName != nil {
		errs = append(errs, validateDisplayName(*input.DisplayName))
	}
	if input.Bio != nil {
		errs = append(errs, validateBio(*input.Bio))
	}
	if len(input.Links) > maxLinks {
		errs = append(errs, invalidField("links", validation.TooMany, validation.Params{"max": maxLinks}))
	}
	links, err := normalizeLinks(input.Links)
	errs = append(errs, err)
	if err := joinInvalid(errs...); err != nil {
		return nil, err
	}
	input.Links = links

	user, err := s.repo.UpdateUser(ctx, mapUpdateInputToRepoParams(viewer.UserID, input))
	if err != nil {
		return nil, mapRepoErr("update profile", err)
	}
	return mapUserToPrivateProfile(user), nil
}

func (s *usersUsecase) UpdateAvatar(ctx context.Context, viewer *Viewer, file *multipart.FileHeader) (*dtos.PrivateProfileData, error) {
	return s.uploadImage(ctx, viewer.UserID, file, "avatars", func(url *string) *infrastructure.UpdateUserParams {
		return &infrastructure.UpdateUserParams{UserID: viewer.UserID, AvatarURL: url}
	})
}

func (s *usersUsecase) RemoveAvatar(ctx context.Context, viewer *Viewer) (*dtos.PrivateProfileData, error) {
	user, err := s.repo.UpdateUser(ctx, &infrastructure.UpdateUserParams{UserID: viewer.UserID, RemoveAvatar: true})
	if err != nil {
		return nil, mapRepoErr("remove avatar", err)
	}
	return mapUserToPrivateProfile(user), nil
}

func (s *usersUsecase) UpdateBanner(ctx context.Context, viewer *Viewer, file *multipart.FileHeader) (*dtos.PrivateProfileData, error) {
	return s.uploadImage(ctx, viewer.UserID, file, "banners", func(url *string) *infrastructure.UpdateUserParams {
		return &infrastructure.UpdateUserParams{UserID: viewer.UserID, BannerURL: url}
	})
}

func (s *usersUsecase) RemoveBanner(ctx context.Context, viewer *Viewer) (*dtos.PrivateProfileData, error) {
	user, err := s.repo.UpdateUser(ctx, &infrastructure.UpdateUserParams{UserID: viewer.UserID, RemoveBanner: true})
	if err != nil {
		return nil, mapRepoErr("remove banner", err)
	}
	return mapUserToPrivateProfile(user), nil
}

func (s *usersUsecase) uploadImage(
	ctx context.Context,
	userID string,
	file *multipart.FileHeader,
	subdir string,
	buildParams func(url *string) *infrastructure.UpdateUserParams,
) (*dtos.PrivateProfileData, error) {
	url, err := s.images.Upload(file, subdir)
	if err != nil {
		if errors.Is(err, images.ErrFileTooLarge) {
			return nil, ErrFileTooLarge
		}
		if errors.Is(err, images.ErrInvalidFileType) {
			return nil, ErrInvalidFileType
		}
		return nil, fmt.Errorf("upload %s: %w", subdir, err)
	}

	user, err := s.repo.UpdateUser(ctx, buildParams(&url)); 
	if err != nil {
		return nil, mapRepoErr("upload "+subdir, err)
	}
	return mapUserToPrivateProfile(user), nil
}

func (s *usersUsecase) Follow(ctx context.Context, viewer *Viewer, targetUsername string) error {
	followedID, err := s.repo.GetUserIDByUsername(ctx, targetUsername)
	if err != nil {
		return mapRepoErr("follow", err)
	}

	if followedID == viewer.UserID {
		return ErrCannotFollowSelf
	}

	if err := s.repo.Follow(ctx, viewer.UserID, followedID); err != nil {
		return mapRepoErr("follow", err)
	}
	return nil
}

func (s *usersUsecase) Unfollow(ctx context.Context, viewer *Viewer, targetUsername string) error {
	followedID, err := s.repo.GetUserIDByUsername(ctx, targetUsername)
	if err != nil {
		return mapRepoErr("unfollow", err)
	}

	if err := s.repo.Unfollow(ctx, viewer.UserID, followedID); err != nil {
		return fmt.Errorf("unfollow: %w", err)
	}
	return nil
}

// maxBriefs is how many users are looked up in one request.
const maxBriefs = 100

func (s *usersUsecase) GetBriefs(ctx context.Context, ids []string) ([]dtos.UserBrief, error) {
	if len(ids) == 0 {
		return []dtos.UserBrief{}, nil
	}
	briefs, err := s.repo.GetBriefsByIDs(ctx, briefKeys(ids))
	if err != nil {
		return nil, mapRepoErr("get briefs", err)
	}
	return briefs, nil
}

// GetBriefsByUsernames finds users regardless of the case of the usernames.
// Those that don't exist are left out.
func (s *usersUsecase) GetBriefsByUsernames(ctx context.Context, usernames []string) ([]dtos.UserBrief, error) {
	if len(usernames) == 0 {
		return []dtos.UserBrief{}, nil
	}
	briefs, err := s.repo.GetBriefsByUsernames(ctx, briefKeys(usernames))
	if err != nil {
		return nil, mapRepoErr("get briefs by usernames", err)
	}
	return briefs, nil
}

// briefKeys drops empty and repeated keys past the first maxBriefs.
func briefKeys(keys []string) []string {
	if len(keys) > maxBriefs {
		keys = keys[:maxBriefs]
	}
	seen := make(map[string]struct{}, len(keys))
	deduped := make([]string, 0, len(keys))
	for _, key := range keys {
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		deduped = append(deduped, key)
	}
	return deduped
}

func (s *usersUsecase) UpdateStats(ctx context.Context, statName dtos.UserStatName, stats map[string]int) error {
	if len(stats) == 0 || len(stats) > 50 {
		return ErrInvalidData
	}

	for _, v := range stats {
		if v < 0 { return ErrInvalidData }
	} 

	err := s.repo.UpdateStats(ctx, statName, stats)
	if err != nil {
		return mapRepoErr("update session stats", err)
	}
	return nil
}