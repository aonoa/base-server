package biz

import (
	"testing"

	pb "base-server/api/gen/go/base_api/v1"
)

func TestNormalizeRelativeActivePaths(t *testing.T) {
	relativeActivePath := "antd"
	absoluteActivePath := "/system/user"
	emptyActivePath := ""

	items := []*pb.SysMenuListItem{
		{
			Path: "/demos",
			Children: []*pb.SysMenuListItem{
				{
					Path: "antd",
					Meta: &pb.Meta{ActivePath: &relativeActivePath},
				},
				{
					Path: "upload",
					Meta: &pb.Meta{ActivePath: &emptyActivePath},
				},
			},
		},
		{
			Path: "/system",
			Children: []*pb.SysMenuListItem{
				{
					Path: "/system/user",
					Meta: &pb.Meta{ActivePath: &absoluteActivePath},
				},
			},
		},
	}

	normalizeRelativeActivePaths(items, "")

	if got := items[0].Children[0].Meta.GetActivePath(); got != "/demos/antd" {
		t.Fatalf("unexpected nested activePath: %q", got)
	}
	if got := items[0].Children[1].Meta.GetActivePath(); got != "" {
		t.Fatalf("empty activePath should stay empty, got %q", got)
	}
	if got := items[1].Children[0].Meta.GetActivePath(); got != "/system/user" {
		t.Fatalf("absolute activePath should stay unchanged, got %q", got)
	}
}

func TestNormalizeRelativeActivePathsDeepNesting(t *testing.T) {
	relativeActivePath := "menu2-1"
	items := []*pb.SysMenuListItem{
		{
			Path: "/demos",
			Children: []*pb.SysMenuListItem{
				{
					Path: "nested",
					Children: []*pb.SysMenuListItem{
						{
							Path: "menu2",
							Children: []*pb.SysMenuListItem{
								{
									Path: "menu2-1",
									Meta: &pb.Meta{ActivePath: &relativeActivePath},
								},
							},
						},
					},
				},
			},
		},
	}

	normalizeRelativeActivePaths(items, "")

	got := items[0].Children[0].Children[0].Children[0].Meta.GetActivePath()
	if got != "/demos/nested/menu2/menu2-1" {
		t.Fatalf("unexpected deep activePath: %q", got)
	}
}
