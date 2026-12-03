<?php

namespace App\Console\Commands;

use Illuminate\Console\Command;

class PrunePosts extends Command
{
    protected $signature = 'posts:prune {--days=30}';

    public function handle(): int
    {
        return self::SUCCESS;
    }
}
