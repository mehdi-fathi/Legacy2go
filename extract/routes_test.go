package extract

import (
	"strings"
	"testing"
)

func TestResourceRoutes(t *testing.T) {
	src := `<?php
Route::prefix('admin')->middleware('auth')->group(function () {
    Route::apiResource('posts', PostController::class)->only(['index', 'show']);
});
`
	routes := Routes(src, "routes/api.php", "api")
	if len(routes) != 2 {
		t.Fatalf("routes = %#v", routes)
	}
	if routes[0].Method != "GET" || routes[0].URI != "/admin/posts" || routes[0].Handler != "index" {
		t.Fatalf("index = %#v", routes[0])
	}
	if routes[1].URI != "/admin/posts/{post}" || routes[1].Handler != "show" {
		t.Fatalf("show = %#v", routes[1])
	}
	if strings.Join(routes[0].Middleware, ",") != "auth" {
		t.Fatalf("middleware = %#v", routes[0].Middleware)
	}
	if routes[0].Name != "posts.index" {
		t.Fatalf("name = %s", routes[0].Name)
	}
}
