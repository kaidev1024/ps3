package ps3

import (
	"context"
	"strings"
	"testing"
)

// The key builders are one Sprintf each, but their output is the storage
// layout: reorder the arguments or rename a segment and every object
// already in R2 is orphaned, with nothing failing at write time. The keys
// below are pinned so that change has to be deliberate.

func TestGetAvatarImageKey(t *testing.T) {
	t.Run("builds folder/pageID/imageID/size.webp", func(t *testing.T) {
		got := getAvatarImageKey(AvatarR2FolderUser, "page-1", "image-1", ImageSizeLg)
		if want := "user/page-1/image-1/lg.webp"; got != want {
			t.Errorf("expected %q, got %q", want, got)
		}
	})

	t.Run("every size and folder lands under the folder", func(t *testing.T) {
		for _, folder := range AllAvatarR2Folder {
			for _, size := range []ImageSize{ImageSizeSm, ImageSizeMd, ImageSizeLg} {
				got := getAvatarImageKey(folder, "page-1", "image-1", size)
				want := folder.String() + "/page-1/image-1/" + string(size) + ".webp"
				if got != want {
					t.Errorf("expected %q, got %q", want, got)
				}
			}
		}
	})
}

func TestGetPageImageKey(t *testing.T) {
	t.Run("builds folder/pageID/imageID/size.webp", func(t *testing.T) {
		got := getPageImageKey(PageR2FolderArena, "page-1", "image-1", ImageSizeLg)
		if want := "arena/page-1/image-1/lg.webp"; got != want {
			t.Errorf("expected %q, got %q", want, got)
		}
	})

	t.Run("every size and folder lands under the folder", func(t *testing.T) {
		for _, folder := range AllPageR2Folder {
			for _, size := range []ImageSize{ImageSizeSm, ImageSizeMd, ImageSizeLg} {
				got := getPageImageKey(folder, "page-1", "image-1", size)
				want := folder.String() + "/page-1/image-1/" + string(size) + ".webp"
				if got != want {
					t.Errorf("expected %q, got %q", want, got)
				}
			}
		}
	})

	t.Run("matches the avatar layout", func(t *testing.T) {
		// Both are folder/pageID/imageID/size.webp; only the bucket
		// differs. Keeping them identical is what lets the two upload
		// paths share the same shape.
		avatar := getAvatarImageKey(AvatarR2FolderUser, "page-1", "image-1", ImageSizeMd)
		page := getPageImageKey(PageR2FolderUser, "page-1", "image-1", ImageSizeMd)
		if avatar != page {
			t.Errorf("expected identical keys for the same folder name, got %q and %q", avatar, page)
		}
	})
}

func TestGetSubjectImageKey(t *testing.T) {
	t.Run("builds folder/creationHour/imageID/size.webp", func(t *testing.T) {
		got := getSubjectImageKey(SubjectR2FolderPost, 471234, "image-1", ImageSizeLg)
		if want := "post/471234/image-1/lg.webp"; got != want {
			t.Errorf("expected %q, got %q", want, got)
		}
	})

	t.Run("every size and folder lands under the folder", func(t *testing.T) {
		for _, folder := range AllSubjectR2Folder {
			for _, size := range []ImageSize{ImageSizeSm, ImageSizeMd, ImageSizeLg} {
				got := getSubjectImageKey(folder, 471234, "image-1", size)
				want := folder.String() + "/471234/image-1/" + string(size) + ".webp"
				if got != want {
					t.Errorf("expected %q, got %q", want, got)
				}
			}
		}
	})

	t.Run("creationHour is rendered as a plain integer", func(t *testing.T) {
		// %d, not %v on a wrapped type: the hour is a path segment, so
		// anything but digits would fork the layout.
		cases := []struct {
			hour int32
			want string
		}{
			{0, "post/0/image-1/lg.webp"},
			{1, "post/1/image-1/lg.webp"},
			{471234, "post/471234/image-1/lg.webp"},
			{2147483647, "post/2147483647/image-1/lg.webp"},
		}
		for _, c := range cases {
			if got := getSubjectImageKey(SubjectR2FolderPost, c.hour, "image-1", ImageSizeLg); got != c.want {
				t.Errorf("hour %d: expected %q, got %q", c.hour, c.want, got)
			}
		}
	})
}

func TestImageKeysShareShape(t *testing.T) {
	// Every key is four segments ending in .webp. Downstream consumers
	// split these paths, so the segment count is part of the contract.
	keys := []string{
		getAvatarImageKey(AvatarR2FolderUser, "page-1", "image-1", ImageSizeLg),
		getPageImageKey(PageR2FolderArena, "page-1", "image-1", ImageSizeSm),
		getSubjectImageKey(SubjectR2FolderPost, 471234, "image-1", ImageSizeMd),
	}
	for _, key := range keys {
		if segments := strings.Split(key, "/"); len(segments) != 4 {
			t.Errorf("%q: expected 4 segments, got %d", key, len(segments))
		}
		if !strings.HasSuffix(key, ".webp") {
			t.Errorf("%q: expected a .webp suffix", key)
		}
		if strings.HasPrefix(key, "/") {
			t.Errorf("%q: expected no leading slash", key)
		}
		if strings.Contains(key, "//") {
			t.Errorf("%q: contains an empty segment", key)
		}
	}
}

func TestImageSizes(t *testing.T) {
	t.Run("IMAGES_LEN matches imageSizes", func(t *testing.T) {
		// Upload*Images validates len(images) against IMAGES_LEN but then
		// ranges over imageSizes and indexes images[i]. If imageSizes
		// ever grows past IMAGES_LEN that is an out-of-range panic at
		// runtime, so the two declarations must stay in lockstep.
		if len(imageSizes) != IMAGES_LEN {
			t.Errorf("len(imageSizes) = %d, IMAGES_LEN = %d - Upload*Images will panic", len(imageSizes), IMAGES_LEN)
		}
	})

	t.Run("imageSizes is the derived sizes, smallest first", func(t *testing.T) {
		want := []ImageSize{ImageSizeSm, ImageSizeMd}
		if len(imageSizes) != len(want) {
			t.Fatalf("expected %d sizes, got %d", len(want), len(imageSizes))
		}
		for i, size := range want {
			if imageSizes[i] != size {
				t.Errorf("imageSizes[%d] = %q, want %q", i, imageSizes[i], size)
			}
		}
	})

	t.Run("lg is excluded from imageSizes", func(t *testing.T) {
		// lg is the original: it's what gets presigned for upload and
		// what Download*Image fetches, never one of the derived images
		// Upload*Images writes. Including it would make callers pass a
		// third image.
		for _, size := range imageSizes {
			if size == ImageSizeLg {
				t.Error("ImageSizeLg must not be in imageSizes - it is the uploaded original, not a derived size")
			}
		}
	})

	t.Run("size values are the path segments they look like", func(t *testing.T) {
		cases := []struct {
			size ImageSize
			want string
		}{
			{ImageSizeSm, "sm"},
			{ImageSizeMd, "md"},
			{ImageSizeLg, "lg"},
		}
		for _, c := range cases {
			if string(c.size) != c.want {
				t.Errorf("expected %q, got %q", c.want, string(c.size))
			}
		}
	})
}

func TestUploadImagesRejectsWrongImageCount(t *testing.T) {
	// The length guard returns before any S3 call, so this is safe to
	// exercise without an initialized client. The happy path is not
	// covered here: it reaches the package-level s3c, which has no seam
	// for a fake.
	counts := []int{0, 1, 3, 10}
	for _, n := range counts {
		images := make([][]byte, n)

		if err := UploadAvatarImages(context.Background(), AvatarR2FolderUser, "page-1", "image-1", images); err == nil {
			t.Errorf("UploadAvatarImages with %d images: expected an error", n)
		}
		if err := UploadPageImages(context.Background(), PageR2FolderArena, "page-1", "image-1", images); err == nil {
			t.Errorf("UploadPageImages with %d images: expected an error", n)
		}
		if err := UploadSubjectImages(context.Background(), SubjectR2FolderPost, 471234, "image-1", images); err == nil {
			t.Errorf("UploadSubjectImages with %d images: expected an error", n)
		}
	}
}
