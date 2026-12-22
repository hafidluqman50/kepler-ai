package chathandler

import (
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"
)

// Tier: per-process, set once by Configure.
var chatServices *chat.Services

func Configure(configured *chat.Services) { chatServices = configured }
