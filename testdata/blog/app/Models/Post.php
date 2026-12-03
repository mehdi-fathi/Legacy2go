<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Database\Eloquent\Relations\HasMany;
use Illuminate\Database\Eloquent\SoftDeletes;

class Post extends Model
{
    use SoftDeletes;

    protected $fillable = ['title', 'body', 'excerpt', 'published_at'];

    protected $casts = [
        'published_at' => 'datetime',
        'votes' => 'integer',
    ];

    protected static function booted(): void
    {
        static::addGlobalScope('published', function ($query) {
            $query->whereNotNull('published_at');
        });
    }

    public function user(): BelongsTo
    {
        return $this->belongsTo(User::class);
    }

    public function comments(): HasMany
    {
        return $this->hasMany(Comment::class);
    }

    public function getExcerptAttribute(): string
    {
        return (string) $this->body;
    }
}
