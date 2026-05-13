# getMongoData

A go service to get MongoDB health data by internally using getMogoData js script. 

## Prerequisites

Ensure that the appropriate binaries for `getMongoData` are compiled. Please refer to [compile.md](compile.md) for detailed compilation instructions.

## Running the Server

1. Navigate to the `src` directory:
   ```bash
   cd src
   ```

2. Start the server:
   ```bash
   go run server.go
   ```

## API Usage

Once the server is running, you can retrieve data by making a POST request to the API endpoint.

**Endpoint:** `POST /`

**Request Body:**
Provide the URI in the body of the request.

```json
{
  "uri": "mongodb://your_connection_string"
}
```

**Example Request:**

```bash
curl -X POST http://localhost:<PORT> -d '{"uri": "mongodb://your_connection_string"}'
```
