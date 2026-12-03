<?php

use Illuminate\Support\Facades\Broadcast;

Broadcast::channel('posts.{post}', function ($user, $post) {
    return true;
});
