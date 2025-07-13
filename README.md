./s_kill.sh && ./start.sh

# 📚 Literary lions forum

## 📋 Overview
Literary lions forum is internet forum webpage where all the "Literary lions" book club members can communicate, associate categories with posts, like/dislike posts & comments, and filter posts.

Forum is streamlined digital space, what will empower Literary Lions to embrace the power of online discussion, fosterin deeper connections, enriching their reading journeys, and ensuring the book club roars with literary passion of years to come.

---

## ✨ Features

- Users can register and login.
- Registered/logged in users can create posts and comments.
- Registered users can associate categories with posts.
- Display posts and comments to all users, even those not registered.
- Registered users can like/dislike posts and comments.
- Displays number of likes and dislikes to all users.
- Allows users to filter posts by category, created posts (for registered users), and liked posts (for registered users).


## Tech stack
- Runs on Go programming language.
- Utilizes SQLite lightweight embedded database to store forum data (users,posts,comments,etc.)

... more to add


---

## 📁 Project Structure
```
literary-lions/
|
├── cookiejar/
|   ├── cookiejar.go        # Cookie handling
|
├── Frontend/               # Contains assets, css and html files for frontend.
|   ├── assets/             # Files for icons etc.
|       ├── profiles/       # Default profile icons.
|   ├── css/                # Cascading style sheets.
|   ├── html/               # HTML files.
|
├── Handlers/
|   ├── home.go
|   ├── login.go
|   ├── logout.go
|   ├── profile_edit.go
|   ├── profile.go
|   ├── register.go
|
├── go.mod
├── go.sum
├── lions
├── main.go
├── notes.db
├── README.mod              # This file
├── s_kill.sh               # Script to stop webserver
├── start.sh                # Sricpt to start webserver

```
---

## 📦 Installation & Setup
### 📥 Prerequisites
Go (version 1.24+ recommended)
➔ Install from Go official site ( https://go.dev/ )
➔ Install go-sqlite3 driver ( https://pkg.go.dev/github.com/mattn/go-sqlite3 )

---

### 🚀 Installation Steps
**1️⃣ Clone the repository:**

```
git clone https://gitea.kood.tech/jukkamaaninka/stations.git
cd literary-lions
```

**2️⃣ Starting the application:**

```
./start.sh
```

---

### Runnin the Application using Docker 🐳

1. **Build the docker image using terminal.**

```
docker build -t docker build -t lions-forum .
```

2. **Run the container:**

```sh
docker run -p 8080:8080 lions-forum
```

#### OR

1. You can also build and run the container using the 
    [docker-compose.yml] file using this command:

```
docker-compose up --build
```

👥 Collaborators
- Chavilah Wong 
- Iida Puomila
- Jukka Maaninka

---

## Version history:

- 1.0
    - Structural build.