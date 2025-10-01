# Simple Chat Application API

## Overview
A simple chat application where users join by providing name and email. A UUID is generated for each user (not stored in DB). Chat messages and rooms are stored in the database.

## Architecture Flow
1. User joins chat → Gets UUID and token
2. User creates/joins rooms
3. Users send messages in rooms
4. All chat data (rooms, messages, memberships) stored in DB
5. User data (name, email) NOT stored in DB

---

## API Endpoints

### 1. Join Chat (No Auth Required)
**Endpoint:** `POST /api/chat/join`

**Request Body:**
```json
{
  "name": "John Doe",
  "email": "john@example.com"
}
```

**Response:**
```json
{
  "userId": "550e8400-e29b-41d4-a716-446655440000",
  "name": "John Doe",
  "email": "john@example.com",
  "token": "550e8400-e29b-41d4-a716-446655440000",
  "createdAt": "2025-10-01T10:30:00Z"
}
```

**Note:** Save the `userId` as your authentication token. Use it in the Authorization header for all subsequent requests.

---

### 2. Create Chat Room (Auth Required)
**Endpoint:** `POST /api/chat/rooms`

**Headers:**
```
Authorization: Bearer <your-userId>
```

**Request Body:**
```json
{
  "name": "General Discussion",
  "description": "A place for general chat",
  "isGroup": true,
  "memberIds": ["uuid1", "uuid2"]
}
```

**Response:**
```json
{
  "roomId": "650e8400-e29b-41d4-a716-446655440000",
  "name": "General Discussion",
  "description": "A place for general chat",
  "isGroup": true,
  "createdAt": "2025-10-01T10:35:00Z"
}
```

---

### 3. Get User Rooms (Auth Required)
**Endpoint:** `GET /api/chat/rooms`

**Headers:**
```
Authorization: Bearer <your-userId>
```

**Response:**
```json
{
  "rooms": [
    {
      "id": "650e8400-e29b-41d4-a716-446655440000",
      "name": "General Discussion",
      "description": "A place for general chat",
      "isGroup": true,
      "isActive": true,
      "createdAt": "2025-10-01T10:35:00Z",
      "lastMessage": {
        "id": "750e8400-e29b-41d4-a716-446655440000",
        "roomId": "650e8400-e29b-41d4-a716-446655440000",
        "senderId": "550e8400-e29b-41d4-a716-446655440000",
        "message": "Hello everyone!",
        "messageType": "text",
        "isRead": false,
        "isEdited": false,
        "createdAt": "2025-10-01T10:40:00Z"
      }
    }
  ],
  "total": 1
}
```

---

### 4. Send Message (Auth Required)
**Endpoint:** `POST /api/chat/messages`

**Headers:**
```
Authorization: Bearer <your-userId>
```

**Request Body:**
```json
{
  "roomId": "650e8400-e29b-41d4-a716-446655440000",
  "message": "Hello everyone!",
  "messageType": "text"
}
```

**Response:**
```json
{
  "messageId": "750e8400-e29b-41d4-a716-446655440000",
  "roomId": "650e8400-e29b-41d4-a716-446655440000",
  "senderId": "550e8400-e29b-41d4-a716-446655440000",
  "message": "Hello everyone!",
  "messageType": "text",
  "createdAt": "2025-10-01T10:40:00Z"
}
```

---

### 5. Get Messages (Auth Required)
**Endpoint:** `GET /api/chat/messages?roomId=<roomId>&limit=50&offset=0`

**Headers:**
```
Authorization: Bearer <your-userId>
```

**Query Parameters:**
- `roomId` (required): UUID of the chat room
- `limit` (optional): Number of messages to fetch (default: 50)
- `offset` (optional): Offset for pagination (default: 0)

**Response:**
```json
{
  "messages": [
    {
      "id": "750e8400-e29b-41d4-a716-446655440000",
      "roomId": "650e8400-e29b-41d4-a716-446655440000",
      "senderId": "550e8400-e29b-41d4-a716-446655440000",
      "message": "Hello everyone!",
      "messageType": "text",
      "isRead": false,
      "isEdited": false,
      "createdAt": "2025-10-01T10:40:00Z"
    }
  ],
  "total": 1
}
```

---

### 6. Edit Message (Auth Required)
**Endpoint:** `PUT /api/chat/messages/:id`

**Headers:**
```
Authorization: Bearer <your-userId>
```

**Request Body:**
```json
{
  "message": "Hello everyone! (edited)"
}
```

**Response:**
```json
{
  "message": "message updated successfully"
}
```

**Note:** Only the sender can edit their own messages.

---

### 7. Delete Message (Auth Required)
**Endpoint:** `DELETE /api/chat/messages/:id`

**Headers:**
```
Authorization: Bearer <your-userId>
```

**Response:**
```json
{
  "message": "message deleted successfully"
}
```

**Note:** Only the sender can delete their own messages.

---

## Usage Example with cURL

### 1. Join Chat
```bash
curl -X POST http://localhost:8080/api/chat/join \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com"
  }'
```

### 2. Create Room
```bash
curl -X POST http://localhost:8080/api/chat/rooms \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer 550e8400-e29b-41d4-a716-446655440000" \
  -d '{
    "name": "General Discussion",
    "isGroup": true
  }'
```

### 3. Send Message
```bash
curl -X POST http://localhost:8080/api/chat/messages \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer 550e8400-e29b-41d4-a716-446655440000" \
  -d '{
    "roomId": "650e8400-e29b-41d4-a716-446655440000",
    "message": "Hello everyone!"
  }'
```

### 4. Get Messages
```bash
curl -X GET "http://localhost:8080/api/chat/messages?roomId=650e8400-e29b-41d4-a716-446655440000&limit=50" \
  -H "Authorization: Bearer 550e8400-e29b-41d4-a716-446655440000"
```

---

## Database Schema

### Tables Created:
1. **chat_rooms** - Stores chat room information
2. **chat_messages** - Stores all messages
3. **chat_room_members** - Stores room membership

### Key Features:
- ✅ No user table (users are temporary with UUID only)
- ✅ Chat rooms can be 1-on-1 or group
- ✅ Messages are persistent
- ✅ Message editing and deletion
- ✅ Room membership tracking
- ✅ Last message for each room

---

## Implementation Notes

1. **No User Storage:** User details (name, email) are NOT stored in the database. Only the UUID is used for tracking messages and room membership.

2. **Simple Authentication:** The token returned from `/join` is actually the user's UUID. This is used as a Bearer token for authentication.

3. **Chat Persistence:** All chat data (rooms, messages, memberships) is stored in PostgreSQL.

4. **Real-time Support:** This implementation can be extended with WebSockets for real-time messaging.

5. **Security Consideration:** In production, you should:
   - Implement proper JWT tokens
   - Add rate limiting
   - Validate user ownership
   - Add message encryption
   - Implement proper session management