# Hugo Manager

A powerful web-based editor for Hugo static sites, built with Go and Bootstrap 5.

[中文文档](README_CN.md) | [English](README.md)

## Features

### 📝 Content Management
- **File Management**: Browse, edit, and manage Hugo content files with syntax highlighting
- **Article Editor**: Independent editor pages with Markdown support and front matter editing
- **Create New Articles**: Quick article creation with customizable templates
- **File Operations**: Upload, delete, rename, and organize content files

### 🖼️ Static File Management
- **Complete Static Directory Management**: View and manage all files in Hugo's static directory
- **Image Preview**: Large image preview with zoom functionality
- **File Type Support**: Support for images, CSS, JS, HTML, documents, and more
- **Download Files**: One-click download for any file type
- **Directory Navigation**: Multi-level directory support with tree view
- **File Statistics**: Real-time statistics of file count and disk usage


## Screenshots

### File Management
![File Management](docs/images/file-management.png)

### Static File Management
![Static Files](docs/images/static-files.png)



## Installation

### Requirements
- Go 1.24 or higher
- Hugo (for site generation)
- SSH access to deployment server (optional)
- **No external SSH tools required** (built-in SSH support)

### Quick Start

1. **Clone the repository**
   ```bash
   git clone https://github.com/grabbyte/hugoeditor.git
   cd hugoeditor
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Configure Hugo project path**
   - Edit `config.json` or use the web interface
   - Set your Hugo project root directory path

4. **Run the application**
   ```bash
   go run main.go
   ```

5. **Access the web interface**
   - Open your browser and visit: `http://localhost:8080`
   - Configure your Hugo project path in Settings

## Development


### Building for Production

```bash
# Build for current platform
go build -o hugoeditor main.go

# Build for Linux
GOOS=linux GOARCH=amd64 go build -o hugoeditor-linux main.go

# Build for Windows
GOOS=windows GOARCH=amd64 go build -o hugoeditor.exe main.go
```
 
 

## Acknowledgments

- [Hugo](https://gohugo.io/) - The world's fastest framework for building websites
- [Gin](https://gin-gonic.com/) - HTTP web framework written in Go
- [Bootstrap 5](https://getbootstrap.com/) - Powerful frontend toolkit
- [Bootstrap Icons](https://icons.getbootstrap.com/) - Official icon library

---

Made with ❤️ by the https://blog.grabbyte.com