# MW Log

MW Log is a desktop application for logging medium wave (MW) radio contacts, built with Go and Svelte using the Wails framework. It provides an intuitive interface for amateur radio operators and radio enthusiasts to track their MW band listening activities.

## Features

- **Real-time Radio Control**: Connect to radio equipment via Hamlib/rigctld for frequency control and monitoring
- **MW Frequency Logging**: Log contacts on the medium wave band (530-1700 kHz)
- **FCC Database Integration**: Import and search FCC station database for MW stations
- **Location Information**: Automatic calculation of distance, bearing, sunrise, and sunset times for logged stations
- **Automatic Timestamps**: UTC date and time logging with optional auto-update
- **Filtering**: Filter log entries by callsign or frequency
- **Settings Management**: Configure radio control, location, propagation, and equipment settings
- **Data Persistence**: SQLite database for storing log entries locally

## Prerequisites

- Go 1.26 or higher
- Node.js and npm
- Wails3 CLI: `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`
- A C compiler (GCC/Clang — used by CGO for the SQLite driver; for cross-compilation see `wails3 task setup:docker`)
- Hamlib (for radio control, optional)

## Installation

### From Source

1. Clone the repository:
```bash
git clone https://github.com/your-username/mwlog.git
cd mwlog
```

2. Build the application (installs frontend dependencies, generates bindings and icons, and compiles the Go binary automatically):
```bash
wails3 build
```

The executable will be created in the `bin/` directory.

### Build tasks

Wails 3 uses a `Taskfile.yml`-based build system:

```bash
wails3 build            # Build the production binary for your platform
wails3 dev              # Run in development mode (hot reload)
wails3 task run         # Run the built binary
wails3 task package     # Package the build (AppImage/deb/rpm on Linux, .app/dmg on macOS, NSIS installer on Windows)
wails3 build GOOS=windows   # Cross-compile (see Windows taskfile; CGO/sqlite needs `wails3 task setup:docker`)
```

## Usage

1. **Launch the Application**: Run the `mwlog` executable
2. **Configure Settings**: Go to File > Settings to configure:
   - Radio control (rigctld connection details)
   - Your location (latitude, longitude)
   - Equipment information
   - Propagation settings
3. **Connect to Radio**: If using radio control, ensure rigctld is running and connected to your radio
4. **Log Contacts**: Enter station information in the logging form:
   - Date and time (UTC, auto-updating by default)
   - Frequency (kHz)
   - Callsign
   - Location information (city, state/province, country)
   - Notes
5. **Search FCC Database**: Use the FCC list to search for stations by frequency or location
6. **View Logs**: All logged contacts are displayed in the main table

## Radio Control Integration

MW Log can connect to radio equipment using Hamlib's rigctld daemon:

1. Start rigctld with your radio model:
```bash
rigctld -m [model] -r [device] -p [port]
```

2. In MW Log settings, configure the host and port (default: localhost:4532)

3. The application will automatically detect the current frequency and can set frequencies directly

## FCC Database

The application includes functionality to import FCC MW station data. The first time you run the application, it will attempt to import this data automatically. You can manually import or update the FCC database via File > Import FCC Data.

## Keyboard Shortcuts

- `Ctrl+S` - Open Settings dialog
- `Ctrl+I` - Import FCC Data
- `Ctrl+R` - Refresh view
- `Ctrl+Q` - Exit application

## Development

### Prerequisites

- Go 1.26+
- Node.js 14+
- Wails3 CLI: `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`

### Running in Development Mode

```bash
wails3 dev
```

This will start a development server with hot reloading for the frontend.

### Regenerating Frontend Bindings

The frontend calls the Go backend through generated bindings in `frontend/bindings/`.
After changing exported methods on the `App` service in Go, regenerate them:

```bash
wails3 task generate:bindings
```

### Project Structure

```
mwlog/
├── app.go              # Main Go application logic (Wails v3 service)
├── importFCC.go        # FCC data import functionality
├── main.go             # Wails application entry point
├── Taskfile.yml        # Build system entry point (wails3 build / wails3 task ...)
├── frontend/           # Svelte frontend code
│   ├── src/
│   │   ├── App.svelte
│   │   ├── components/
│   │   └── style.css
│   ├── bindings/       # Generated Wails v3 JS bindings (wails3 task generate:bindings)
│   └── package.json
└── build/              # Build configuration, icons and platform packaging assets
    └── config.yml      # Project metadata used to generate platform build assets
```

## Configuration

Settings are stored in `settings.json` in the same directory as the executable. The file contains:

```json
{
  "rigControl": {
    "host": "localhost",
    "port": 4532,
    "pollingInterval": 2000,
    "reconnectionAttempts": 5,
    "reconnectionInterval": 500
  },
  "location": {
    "description": "",
    "latitude": "",
    "longitude": ""
  },
  "propagation": {
    "greylineWidth": 1
  },
  "equipment": {
    "receiver": "DefaultReceiver",
    "antenna": ""
  }
}
```

## Data Storage

All log entries are stored in a SQLite database file named `radio_log.db` in the same directory as the executable.

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes
4. Commit your changes (`git commit -m 'Add amazing feature'`)
5. Push to the branch (`git push origin feature/amazing-feature`)
6. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Built with [Wails](https://wails.io/) - Go and Web Technologies
- Uses [Hamlib](http://hamlib.sourceforge.net/) for radio control
- FCC data integration for MW station information
- Tabulator for data tables
- OpenLayers for mapping (if implemented)

## Support

If you encounter any issues or have questions, please open an issue on the GitHub repository.
