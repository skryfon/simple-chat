# Skryfon Chat - API Documentation & Setup Guide

A real-time chat application with a WhatsApp-inspired dark theme interface. This application allows users to join chat rooms, send messages, and manage conversations in real-time.

---

## 🚀 Quick Start Guide

### Prerequisites
- Go 1.16 or higher
- A modern web browser
- Live Server extension (for VS Code) or any local server

### Step 1: Start the Backend Server

Navigate to your backend directory and start the server on port 8080:

```bash
# Option 1: Using Air (recommended for development - hot reload)
air

# Option 2: Using Make with watch
make watch

# Option 3: Using Make run
make run

# Option 4: Direct Go run
go run main.go
```

The backend server will start on **http://localhost:8080**

### Step 2: Start the Frontend Client

1. Open the `client` folder in your code editor
2. Right-click on `app.html`
3. Select "Open with Live Server" (recommended port: **5500**)
4. The application will open in your default browser at **http://localhost:5500**

> **Note:** If you're not using VS Code Live Server, you can use any other local server tool (Python's http.server, http-server npm package, etc.)

---

## 📖 How to Use the Application

### 1. **Login/Register**
- On first load, you'll see the login screen
- Enter your **Name** (e.g., "John Doe")
- Enter your **Email** (e.g., "john@example.com")
- Click **"Start Chatting"** button
- The system will automatically create a user account or log you in(Note:user login data will be saved in session storage not DB)

### 2. **Create a New Room**
- After login, you'll see the sidebar with your profile
- Click the **"+ New Room"** button
- Enter a **Room Name** (e.g., "General Discussion")
- Optionally add a **Description**
- Click **"Create Room"** button
- The new room will appear in your rooms list

### 3. **Join an Existing Room**
- Browse the list of rooms in the left sidebar
- Click on any room to join it
- The chat area will load with the room's message history

### 4. **Send Messages**
- Type your message in the input field at the bottom
- Press **Enter** or click the **Send button (➤)**
- Your message will appear in the chat instantly

### 5. **Edit Your Messages**
- Find your own message (appears on the right with green background)
- Click the **"Edit"** button below the message
- Type the new message text in the prompt
- Click **OK** to save changes
- The message will show an "edited" indicator

### 6. **Delete Your Messages**
- Find your own message
- Click the **"Delete"** button below the message
- Confirm the deletion in the prompt
- The message will be removed from the chat

---

## 🔌 API Endpoints

### Base URL
```
http://localhost:8080/api/chat
```

---

### 1. **User Management**

#### Join Chat / Register User
Create a new user or authenticate existing user.

```http
POST /api/chat/join
```

**Request Body:**
```json
{
  "name": "John Doe",
  "email": "john@example.com"
}
```

**Response (201 Created):**
```json
{
  "userId": "550e8400-e29b-41d4-a716-446655440000",
  "name": "John Doe",
  "email": "john@example.com"
}
```

**Use Case:** Called when user enters name and email on login screen.

---

### 2. **Room Management**

#### Get All Rooms
Retrieve list of all available chat rooms.

```http
GET /api/chat/rooms
```

**Response (200 OK):**
```json
{
  "rooms": [
    {
      "id": "room-uuid-1",
      "name": "General Discussion",
      "description": "Main chat room",
      "isGroup": true,
      "createdAt": "2025-10-01T10:00:00Z",
      "lastMessage": {
        "id": "msg-uuid",
        "message": "Hello everyone!",
        "senderId": "user-uuid",
        "createdAt": "2025-10-01T10:30:00Z"
      }
    }
  ]
}
```

**Use Case:** Called on login and periodically to refresh room list.

---

#### Create New Room
Create a new chat room.

```http
POST /api/chat/rooms
```

**Request Body:**
```json
{
  "name": "Project Team",
  "description": "Team collaboration space",
  "isGroup": true,
  "creatorId": "user-uuid"
}
```

**Response (201 Created):**
```json
{
  "id": "room-uuid",
  "name": "Project Team",
  "description": "Team collaboration space",
  "isGroup": true,
  "creatorId": "user-uuid",
  "createdAt": "2025-10-01T10:00:00Z"
}
```

**Use Case:** Called when user clicks "+ New Room" and fills out the form.

---

#### Get Room Details
Get information about a specific room.

```http
GET /api/chat/rooms/:roomId
```

**Response (200 OK):**
```json
{
  "id": "room-uuid",
  "name": "General Discussion",
  "description": "Main chat room",
  "isGroup": true,
  "createdAt": "2025-10-01T10:00:00Z"
}
```

---

#### Update Room
Update room information (name/description).

```http
PUT /api/chat/rooms/:roomId
```

**Request Body:**
```json
{
  "name": "Updated Room Name",
  "description": "New description"
}
```

**Response (200 OK):**
```json
{
  "id": "room-uuid",
  "name": "Updated Room Name",
  "description": "New description",
  "isGroup": true,
  "updatedAt": "2025-10-01T11:00:00Z"
}
```

---

#### Delete Room
Delete a chat room.

```http
DELETE /api/chat/rooms/:roomId
```

**Response (200 OK):**
```json
{
  "message": "Room deleted successfully"
}
```

---

### 3. **Message Management**

#### Get Messages
Retrieve messages from a specific room.

```http
GET /api/chat/messages?roomId={roomId}&userId={userId}&limit={limit}
```

**Query Parameters:**
- `roomId` (required): UUID of the room
- `userId` (required): UUID of the requesting user
- `limit` (optional): Number of messages to retrieve (default: 50)

**Response (200 OK):**
```json
{
  "messages": [
    {
      "id": "msg-uuid",
      "roomId": "room-uuid",
      "senderId": "user-uuid",
      "message": "Hello everyone!",
      "messageType": "text",
      "isEdited": false,
      "createdAt": "2025-10-01T10:30:00Z"
    }
  ]
}
```

**Use Case:** Called when user selects a room and every 3 seconds to refresh messages.

---

#### Send Message
Send a new message to a room.

```http
POST /api/chat/messages
```

**Request Body:**
```json
{
  "roomId": "room-uuid",
  "senderId": "user-uuid",
  "message": "Hello everyone!",
  "messageType": "text"
}
```

**Response (201 Created):**
```json
{
  "id": "msg-uuid",
  "roomId": "room-uuid",
  "senderId": "user-uuid",
  "message": "Hello everyone!",
  "messageType": "text",
  "isEdited": false,
  "createdAt": "2025-10-01T10:30:00Z"
}
```

**Use Case:** Called when user types a message and presses Enter or clicks send button.

---

#### Edit Message
Edit an existing message (only your own messages).

```http
PUT /api/chat/messages/:messageId
```

**Request Body:**
```json
{
  "message": "Updated message text",
  "senderId": "user-uuid"
}
```

**Response (200 OK):**
```json
{
  "id": "msg-uuid",
  "roomId": "room-uuid",
  "senderId": "user-uuid",
  "message": "Updated message text",
  "messageType": "text",
  "isEdited": true,
  "createdAt": "2025-10-01T10:30:00Z",
  "updatedAt": "2025-10-01T10:35:00Z"
}
```

**Use Case:** Called when user clicks "Edit" button on their own message.

---

#### Delete Message
Delete a message (only your own messages).

```http
DELETE /api/chat/messages/:messageId?senderId={senderId}
```

**Query Parameters:**
- `senderId` (required): UUID of the message sender (for verification)

**Response (200 OK):**
```json
{
  "message": "Message deleted successfully"
}
```

**Use Case:** Called when user clicks "Delete" button on their own message.

---

## 🔐 Security Notes

- **User Verification:** Edit and delete operations require `senderId` to ensure users can only modify their own content
- **CORS:** Ensure your backend has proper CORS configuration to allow requests from the frontend
- **Input Validation:** All user inputs are validated on the backend

---

## 🐛 Troubleshooting

### Backend won't start
- Check if port 8080 is already in use
- Verify Go is installed: `go version`
- Check for syntax errors in your Go code

### Frontend won't load
- Ensure Live Server is running on port 5500
- Check browser console for errors
- Verify the API_BASE URL in app.html matches your backend

### Messages not appearing
- Check if the backend server is running
- Open browser DevTools and check Network tab
- Verify the room ID is valid
- Check if user is properly authenticated

### Can't create rooms
- Ensure you're logged in (currentUser is set)
- Check if the backend has database connectivity
- Verify the request body format

---

## 📝 Message Types

Currently supported message types:
- `text`: Plain text messages

Future support planned for:
- `image`: Image attachments
- `file`: File attachments
- `audio`: Voice messages
- `video`: Video messages

---

## 🔄 Auto-Refresh Behavior

- **Messages:** Auto-refresh every 3 seconds when a room is selected
- **Rooms List:** Refreshed after sending a message or creating a room
- **Polling:** Uses simple interval-based polling (consider WebSocket for production)

---

## 💡 Tips for Developers

### For Junior Developers
1. Start by exploring the `/join` endpoint to understand authentication
2. Test endpoints using tools like Postman or Thunder Client
3. Read through the request/response examples carefully
4. Check the browser console for any error messages
5. Use the Network tab in DevTools to see actual API calls

### For Senior Developers
1. Consider implementing WebSocket for real-time updates instead of polling
2. Add authentication middleware (JWT/OAuth)
3. Implement rate limiting for API endpoints
4. Add database transactions for consistency
5. Set up proper logging and monitoring
6. Consider adding unit and integration tests
7. Implement proper error handling and status codes

---

## 📊 Database Schema (Reference)

### Users Table
```
- id (UUID, Primary Key)
- name (String)
- email (String, Unique)
- created_at (Timestamp)
```

### Rooms Table
```
- id (UUID, Primary Key)
- name (String)
- description (String)
- is_group (Boolean)
- creator_id (UUID, Foreign Key)
- created_at (Timestamp)
```

### Messages Table
```
- id (UUID, Primary Key)
- room_id (UUID, Foreign Key)
- sender_id (UUID, Foreign Key)
- message (Text)
- message_type (String)
- is_edited (Boolean)
- created_at (Timestamp)
- updated_at (Timestamp)
```

---

## 📞 Support

For issues or questions:
1. Check the troubleshooting section above
2. Review the API endpoint documentation
3. Check browser console and network logs
4. Verify backend logs for error messages

---

## 🎨 UI Features

- **Dark Theme:** WhatsApp-inspired dark mode interface
- **Real-time Updates:** Messages refresh automatically
- **Responsive Design:** Works on desktop and mobile
- **Message Actions:** Edit and delete your own messages
- **User Avatars:** Generated from user initials
- **Timestamps:** Shows when messages were sent
- **Edit Indicators:** Shows when messages have been edited

---

**Happy Chatting! 💬**