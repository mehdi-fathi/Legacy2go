<?php

namespace App\Listeners;

use App\Events\PostPublished;

class SendPostNotification
{
    public function handle(PostPublished $event): void
    {
    }
}
