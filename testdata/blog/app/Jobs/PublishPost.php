<?php

namespace App\Jobs;

use App\Models\Post;
use Illuminate\Contracts\Queue\ShouldQueue;

class PublishPost implements ShouldQueue
{
    public function __construct(public Post $post, public string $reason)
    {
    }

    public function handle(): void
    {
    }
}
