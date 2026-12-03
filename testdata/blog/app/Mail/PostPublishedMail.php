<?php

namespace App\Mail;

use Illuminate\Mail\Mailable;

class PostPublishedMail extends Mailable
{
    public function build(): self
    {
        return $this->subject('Your post is live');
    }
}
