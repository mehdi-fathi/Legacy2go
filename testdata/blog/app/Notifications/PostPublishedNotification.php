<?php

namespace App\Notifications;

use Illuminate\Notifications\Notification;

class PostPublishedNotification extends Notification
{
    public function via(object $notifiable): array
    {
        return ['mail'];
    }
}
