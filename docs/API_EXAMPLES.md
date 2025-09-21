# Baimir API Usage Examples

This document provides code examples for integrating with the Baimir API in various programming languages.

## Table of Contents

1. [JavaScript/Node.js](#javascriptnodejs)
2. [Python](#python)
3. [Go](#go)
4. [PHP](#php)
5. [Java](#java)
6. [C#](#c)

## JavaScript/Node.js

### Setup
```bash
npm install axios
```

### Authentication and Basic Operations
```javascript
const axios = require('axios');

class BaimirAPI {
  constructor(baseURL = 'http://localhost:8080/api/v1') {
    this.baseURL = baseURL;
    this.token = null;
    this.client = axios.create({
      baseURL: this.baseURL,
      headers: {
        'Content-Type': 'application/json'
      }
    });

    // Add token to requests automatically
    this.client.interceptors.request.use((config) => {
      if (this.token) {
        config.headers.Authorization = `Bearer ${this.token}`;
      }
      return config;
    });
  }

  async login(email, password) {
    try {
      const response = await this.client.post('/auth/login', {
        email,
        password
      });
      this.token = response.data.tokens.access_token;
      return response.data;
    } catch (error) {
      throw new Error(`Login failed: ${error.response?.data?.error || error.message}`);
    }
  }

  async register(userData) {
    try {
      const response = await this.client.post('/auth/register', userData);
      return response.data;
    } catch (error) {
      throw new Error(`Registration failed: ${error.response?.data?.error || error.message}`);
    }
  }

  async createMachine(machineData) {
    try {
      const response = await this.client.post('/machines', machineData);
      return response.data;
    } catch (error) {
      throw new Error(`Machine creation failed: ${error.response?.data?.error || error.message}`);
    }
  }

  async createRequest(requestData) {
    try {
      const response = await this.client.post('/requests', requestData);
      return response.data;
    } catch (error) {
      throw new Error(`Request creation failed: ${error.response?.data?.error || error.message}`);
    }
  }

  async uploadFile(file, entityType, entityId, description) {
    try {
      const formData = new FormData();
      formData.append('file', file);
      formData.append('entity_type', entityType);
      formData.append('entity_id', entityId);
      formData.append('description', description);

      const response = await this.client.post('/files', formData, {
        headers: {
          'Content-Type': 'multipart/form-data'
        }
      });
      return response.data;
    } catch (error) {
      throw new Error(`File upload failed: ${error.response?.data?.error || error.message}`);
    }
  }

  async getRequests(filters = {}) {
    try {
      const response = await this.client.get('/requests', { params: filters });
      return response.data;
    } catch (error) {
      throw new Error(`Get requests failed: ${error.response?.data?.error || error.message}`);
    }
  }
}

// Usage Example
async function example() {
  const api = new BaimirAPI();

  try {
    // Register user
    await api.register({
      email: 'customer@example.com',
      password: 'SecurePass123',
      name: 'John',
      surname: 'Customer',
      role: 'customer',
      phone: '+7-777-123-4567'
    });

    // Login
    await api.login('customer@example.com', 'SecurePass123');

    // Create machine
    const machine = await api.createMachine({
      name: 'CNC Machine Model X',
      type: 'CNC',
      manufacturer: 'TechCorp',
      model: 'TC-2024',
      serial_number: 'TC2024001',
      year: 2024,
      country: 'Kazakhstan',
      location: 'Factory Floor A',
      description: 'High-precision CNC machine'
    });

    // Create repair request
    const request = await api.createRequest({
      customer_id: 1,
      machine_id: machine.machine.id,
      title: 'CNC Spindle Repair',
      description: 'Machine spindle making unusual noise',
      urgency: 'high',
      priority: 'high',
      location: 'Factory Floor A',
      preferred_date: '2025-01-20T10:00:00Z'
    });

    console.log('Request created:', request);

  } catch (error) {
    console.error('Error:', error.message);
  }
}

example();
```

## Python

### Setup
```bash
pip install requests
```

### Authentication and Basic Operations
```python
import requests
import json
from typing import Optional, Dict, Any

class BaimirAPI:
    def __init__(self, base_url: str = 'http://localhost:8080/api/v1'):
        self.base_url = base_url
        self.token: Optional[str] = None
        self.session = requests.Session()
        self.session.headers.update({'Content-Type': 'application/json'})

    def _make_request(self, method: str, endpoint: str, **kwargs) -> Dict[Any, Any]:
        url = f"{self.base_url}{endpoint}"
        
        if self.token:
            self.session.headers.update({'Authorization': f'Bearer {self.token}'})
        
        response = self.session.request(method, url, **kwargs)
        
        if not response.ok:
            error_data = response.json() if response.content else {}
            raise Exception(f"API Error: {error_data.get('error', response.text)}")
        
        return response.json()

    def login(self, email: str, password: str) -> Dict[Any, Any]:
        data = {'email': email, 'password': password}
        response = self._make_request('POST', '/auth/login', json=data)
        self.token = response['tokens']['access_token']
        return response

    def register(self, user_data: Dict[str, Any]) -> Dict[Any, Any]:
        return self._make_request('POST', '/auth/register', json=user_data)

    def create_machine(self, machine_data: Dict[str, Any]) -> Dict[Any, Any]:
        return self._make_request('POST', '/machines', json=machine_data)

    def create_request(self, request_data: Dict[str, Any]) -> Dict[Any, Any]:
        return self._make_request('POST', '/requests', json=request_data)

    def upload_file(self, file_path: str, entity_type: str, entity_id: int, description: str) -> Dict[Any, Any]:
        # Remove Content-Type header for multipart upload
        headers = {k: v for k, v in self.session.headers.items() if k != 'Content-Type'}
        if self.token:
            headers['Authorization'] = f'Bearer {self.token}'

        with open(file_path, 'rb') as file:
            files = {'file': file}
            data = {
                'entity_type': entity_type,
                'entity_id': str(entity_id),
                'description': description
            }
            
            response = requests.post(
                f"{self.base_url}/files",
                files=files,
                data=data,
                headers=headers
            )
            
            if not response.ok:
                error_data = response.json() if response.content else {}
                raise Exception(f"File upload failed: {error_data.get('error', response.text)}")
            
            return response.json()

    def get_requests(self, filters: Optional[Dict[str, Any]] = None) -> Dict[Any, Any]:
        return self._make_request('GET', '/requests', params=filters or {})

    def send_message(self, message_data: Dict[str, Any]) -> Dict[Any, Any]:
        return self._make_request('POST', '/messages', json=message_data)

    def create_offer(self, offer_data: Dict[str, Any]) -> Dict[Any, Any]:
        return self._make_request('POST', '/offers', json=offer_data)

# Usage Example
def main():
    api = BaimirAPI()

    try:
        # Register customer
        customer_data = {
            'email': 'customer@example.com',
            'password': 'SecurePass123',
            'name': 'John',
            'surname': 'Customer',
            'role': 'customer',
            'phone': '+7-777-123-4567'
        }
        api.register(customer_data)

        # Login
        api.login('customer@example.com', 'SecurePass123')

        # Create machine
        machine_data = {
            'name': 'CNC Machine Model X',
            'type': 'CNC',
            'manufacturer': 'TechCorp',
            'model': 'TC-2024',
            'serial_number': 'TC2024001',
            'year': 2024,
            'country': 'Kazakhstan',
            'location': 'Factory Floor A',
            'description': 'High-precision CNC machine'
        }
        machine = api.create_machine(machine_data)

        # Create repair request
        request_data = {
            'customer_id': 1,
            'machine_id': machine['machine']['id'],
            'title': 'CNC Spindle Repair',
            'description': 'Machine spindle making unusual noise',
            'urgency': 'high',
            'priority': 'high',
            'location': 'Factory Floor A',
            'preferred_date': '2025-01-20T10:00:00Z'
        }
        request = api.create_request(request_data)

        print(f"Request created: {request}")

        # Upload file (if you have a file)
        # api.upload_file('machine_photo.jpg', 'request', request['request']['id'], 'Machine damage photo')

    except Exception as e:
        print(f"Error: {e}")

if __name__ == "__main__":
    main()
```

## Go

### Setup
```bash
go mod init baimir-client
go get github.com/go-resty/resty/v2
```

### Authentication and Basic Operations
```go
package main

import (
    "encoding/json"
    "fmt"
    "log"
    "time"

    "github.com/go-resty/resty/v2"
)

type BaimirClient struct {
    client  *resty.Client
    token   string
    baseURL string
}

type LoginRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

type LoginResponse struct {
    Success bool `json:"success"`
    Tokens  struct {
        AccessToken  string `json:"access_token"`
        RefreshToken string `json:"refresh_token"`
        ExpiresIn    int    `json:"expires_in"`
    } `json:"tokens"`
}

type RegisterRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
    Name     string `json:"name"`
    Surname  string `json:"surname"`
    Role     string `json:"role"`
    Phone    string `json:"phone"`
}

type MachineRequest struct {
    Name         string `json:"name"`
    Type         string `json:"type"`
    Manufacturer string `json:"manufacturer"`
    Model        string `json:"model"`
    SerialNumber string `json:"serial_number"`
    Year         int    `json:"year"`
    Country      string `json:"country"`
    Location     string `json:"location"`
    Description  string `json:"description"`
}

type RepairRequest struct {
    CustomerID    int       `json:"customer_id"`
    MachineID     int       `json:"machine_id"`
    Title         string    `json:"title"`
    Description   string    `json:"description"`
    Urgency       string    `json:"urgency"`
    Priority      string    `json:"priority"`
    Location      string    `json:"location"`
    PreferredDate time.Time `json:"preferred_date"`
}

func NewBaimirClient(baseURL string) *BaimirClient {
    client := resty.New()
    client.SetBaseURL(baseURL)
    client.SetHeader("Content-Type", "application/json")

    return &BaimirClient{
        client:  client,
        baseURL: baseURL,
    }
}

func (c *BaimirClient) Login(email, password string) error {
    loginReq := LoginRequest{
        Email:    email,
        Password: password,
    }

    var loginResp LoginResponse
    resp, err := c.client.R().
        SetBody(loginReq).
        SetResult(&loginResp).
        Post("/auth/login")

    if err != nil {
        return fmt.Errorf("login request failed: %w", err)
    }

    if !resp.IsSuccess() {
        return fmt.Errorf("login failed: %s", resp.String())
    }

    c.token = loginResp.Tokens.AccessToken
    c.client.SetAuthToken(c.token)

    return nil
}

func (c *BaimirClient) Register(req RegisterRequest) error {
    resp, err := c.client.R().
        SetBody(req).
        Post("/auth/register")

    if err != nil {
        return fmt.Errorf("register request failed: %w", err)
    }

    if !resp.IsSuccess() {
        return fmt.Errorf("registration failed: %s", resp.String())
    }

    return nil
}

func (c *BaimirClient) CreateMachine(req MachineRequest) (map[string]interface{}, error) {
    var result map[string]interface{}
    resp, err := c.client.R().
        SetBody(req).
        SetResult(&result).
        Post("/machines")

    if err != nil {
        return nil, fmt.Errorf("create machine request failed: %w", err)
    }

    if !resp.IsSuccess() {
        return nil, fmt.Errorf("create machine failed: %s", resp.String())
    }

    return result, nil
}

func (c *BaimirClient) CreateRequest(req RepairRequest) (map[string]interface{}, error) {
    var result map[string]interface{}
    resp, err := c.client.R().
        SetBody(req).
        SetResult(&result).
        Post("/requests")

    if err != nil {
        return nil, fmt.Errorf("create request failed: %w", err)
    }

    if !resp.IsSuccess() {
        return nil, fmt.Errorf("create request failed: %s", resp.String())
    }

    return result, nil
}

func main() {
    client := NewBaimirClient("http://localhost:8080/api/v1")

    // Register user
    registerReq := RegisterRequest{
        Email:    "customer@example.com",
        Password: "SecurePass123",
        Name:     "John",
        Surname:  "Customer",
        Role:     "customer",
        Phone:    "+7-777-123-4567",
    }

    if err := client.Register(registerReq); err != nil {
        log.Printf("Registration failed: %v", err)
    }

    // Login
    if err := client.Login("customer@example.com", "SecurePass123"); err != nil {
        log.Fatalf("Login failed: %v", err)
    }

    // Create machine
    machineReq := MachineRequest{
        Name:         "CNC Machine Model X",
        Type:         "CNC",
        Manufacturer: "TechCorp",
        Model:        "TC-2024",
        SerialNumber: "TC2024001",
        Year:         2024,
        Country:      "Kazakhstan",
        Location:     "Factory Floor A",
        Description:  "High-precision CNC machine",
    }

    machine, err := client.CreateMachine(machineReq)
    if err != nil {
        log.Fatalf("Create machine failed: %v", err)
    }

    // Extract machine ID
    machineData := machine["machine"].(map[string]interface{})
    machineID := int(machineData["id"].(float64))

    // Create repair request
    preferredDate, _ := time.Parse(time.RFC3339, "2025-01-20T10:00:00Z")
    requestReq := RepairRequest{
        CustomerID:    1,
        MachineID:     machineID,
        Title:         "CNC Spindle Repair",
        Description:   "Machine spindle making unusual noise",
        Urgency:       "high",
        Priority:      "high",
        Location:      "Factory Floor A",
        PreferredDate: preferredDate,
    }

    request, err := client.CreateRequest(requestReq)
    if err != nil {
        log.Fatalf("Create request failed: %v", err)
    }

    fmt.Printf("Request created successfully: %+v\n", request)
}
```

## PHP

### Setup
```bash
composer require guzzlehttp/guzzle
```

### Authentication and Basic Operations
```php
<?php

require_once 'vendor/autoload.php';

use GuzzleHttp\Client;
use GuzzleHttp\Exception\RequestException;

class BaimirAPI
{
    private $client;
    private $token;
    private $baseUrl;

    public function __construct($baseUrl = 'http://localhost:8080/api/v1')
    {
        $this->baseUrl = $baseUrl;
        $this->client = new Client([
            'base_uri' => $baseUrl,
            'headers' => [
                'Content-Type' => 'application/json',
                'Accept' => 'application/json'
            ]
        ]);
    }

    private function makeRequest($method, $endpoint, $options = [])
    {
        if ($this->token) {
            $options['headers']['Authorization'] = 'Bearer ' . $this->token;
        }

        try {
            $response = $this->client->request($method, $endpoint, $options);
            return json_decode($response->getBody()->getContents(), true);
        } catch (RequestException $e) {
            $response = $e->getResponse();
            $errorBody = $response ? $response->getBody()->getContents() : $e->getMessage();
            $errorData = json_decode($errorBody, true);
            throw new Exception($errorData['error'] ?? $errorBody);
        }
    }

    public function login($email, $password)
    {
        $data = [
            'email' => $email,
            'password' => $password
        ];

        $response = $this->makeRequest('POST', '/auth/login', ['json' => $data]);
        $this->token = $response['tokens']['access_token'];
        return $response;
    }

    public function register($userData)
    {
        return $this->makeRequest('POST', '/auth/register', ['json' => $userData]);
    }

    public function createMachine($machineData)
    {
        return $this->makeRequest('POST', '/machines', ['json' => $machineData]);
    }

    public function createRequest($requestData)
    {
        return $this->makeRequest('POST', '/requests', ['json' => $requestData]);
    }

    public function uploadFile($filePath, $entityType, $entityId, $description)
    {
        $options = [
            'multipart' => [
                [
                    'name' => 'file',
                    'contents' => fopen($filePath, 'r'),
                    'filename' => basename($filePath)
                ],
                [
                    'name' => 'entity_type',
                    'contents' => $entityType
                ],
                [
                    'name' => 'entity_id',
                    'contents' => $entityId
                ],
                [
                    'name' => 'description',
                    'contents' => $description
                ]
            ]
        ];

        if ($this->token) {
            $options['headers']['Authorization'] = 'Bearer ' . $this->token;
        }

        return $this->makeRequest('POST', '/files', $options);
    }

    public function getRequests($filters = [])
    {
        $options = [];
        if (!empty($filters)) {
            $options['query'] = $filters;
        }
        return $this->makeRequest('GET', '/requests', $options);
    }

    public function sendMessage($messageData)
    {
        return $this->makeRequest('POST', '/messages', ['json' => $messageData]);
    }

    public function createOffer($offerData)
    {
        return $this->makeRequest('POST', '/offers', ['json' => $offerData]);
    }
}

// Usage Example
try {
    $api = new BaimirAPI();

    // Register user
    $userData = [
        'email' => 'customer@example.com',
        'password' => 'SecurePass123',
        'name' => 'John',
        'surname' => 'Customer',
        'role' => 'customer',
        'phone' => '+7-777-123-4567'
    ];
    $api->register($userData);

    // Login
    $api->login('customer@example.com', 'SecurePass123');

    // Create machine
    $machineData = [
        'name' => 'CNC Machine Model X',
        'type' => 'CNC',
        'manufacturer' => 'TechCorp',
        'model' => 'TC-2024',
        'serial_number' => 'TC2024001',
        'year' => 2024,
        'country' => 'Kazakhstan',
        'location' => 'Factory Floor A',
        'description' => 'High-precision CNC machine'
    ];
    $machine = $api->createMachine($machineData);

    // Create repair request
    $requestData = [
        'customer_id' => 1,
        'machine_id' => $machine['machine']['id'],
        'title' => 'CNC Spindle Repair',
        'description' => 'Machine spindle making unusual noise',
        'urgency' => 'high',
        'priority' => 'high',
        'location' => 'Factory Floor A',
        'preferred_date' => '2025-01-20T10:00:00Z'
    ];
    $request = $api->createRequest($requestData);

    echo "Request created successfully: " . json_encode($request) . "\n";

} catch (Exception $e) {
    echo "Error: " . $e->getMessage() . "\n";
}
?>
```

## Java

### Setup (Maven)
```xml
<dependency>
    <groupId>com.squareup.okhttp3</groupId>
    <artifactId>okhttp</artifactId>
    <version>4.12.0</version>
</dependency>
<dependency>
    <groupId>com.google.code.gson</groupId>
    <artifactId>gson</artifactId>
    <version>2.10.1</version>
</dependency>
```

### Authentication and Basic Operations
```java
import okhttp3.*;
import com.google.gson.Gson;
import com.google.gson.JsonObject;
import java.io.IOException;
import java.util.HashMap;
import java.util.Map;

public class BaimirAPI {
    private final OkHttpClient client;
    private final Gson gson;
    private final String baseUrl;
    private String token;

    public BaimirAPI(String baseUrl) {
        this.baseUrl = baseUrl;
        this.client = new OkHttpClient();
        this.gson = new Gson();
    }

    public BaimirAPI() {
        this("http://localhost:8080/api/v1");
    }

    private JsonObject makeRequest(String method, String endpoint, Object data) throws IOException {
        String url = baseUrl + endpoint;
        Request.Builder requestBuilder = new Request.Builder().url(url);

        if (token != null) {
            requestBuilder.addHeader("Authorization", "Bearer " + token);
        }

        RequestBody body = null;
        if (data != null) {
            String json = gson.toJson(data);
            body = RequestBody.create(json, MediaType.get("application/json; charset=utf-8"));
        }

        Request request;
        switch (method.toUpperCase()) {
            case "POST":
                request = requestBuilder.post(body != null ? body : RequestBody.create("", null)).build();
                break;
            case "PUT":
                request = requestBuilder.put(body != null ? body : RequestBody.create("", null)).build();
                break;
            case "DELETE":
                request = requestBuilder.delete().build();
                break;
            default:
                request = requestBuilder.get().build();
                break;
        }

        try (Response response = client.newCall(request).execute()) {
            String responseBody = response.body().string();
            if (!response.isSuccessful()) {
                JsonObject errorObj = gson.fromJson(responseBody, JsonObject.class);
                throw new RuntimeException("API Error: " + errorObj.get("error").getAsString());
            }
            return gson.fromJson(responseBody, JsonObject.class);
        }
    }

    public JsonObject login(String email, String password) throws IOException {
        Map<String, String> loginData = new HashMap<>();
        loginData.put("email", email);
        loginData.put("password", password);

        JsonObject response = makeRequest("POST", "/auth/login", loginData);
        this.token = response.getAsJsonObject("tokens").get("access_token").getAsString();
        return response;
    }

    public JsonObject register(Map<String, Object> userData) throws IOException {
        return makeRequest("POST", "/auth/register", userData);
    }

    public JsonObject createMachine(Map<String, Object> machineData) throws IOException {
        return makeRequest("POST", "/machines", machineData);
    }

    public JsonObject createRequest(Map<String, Object> requestData) throws IOException {
        return makeRequest("POST", "/requests", requestData);
    }

    public JsonObject getRequests() throws IOException {
        return makeRequest("GET", "/requests", null);
    }

    public JsonObject sendMessage(Map<String, Object> messageData) throws IOException {
        return makeRequest("POST", "/messages", messageData);
    }

    public JsonObject createOffer(Map<String, Object> offerData) throws IOException {
        return makeRequest("POST", "/offers", offerData);
    }

    // Usage Example
    public static void main(String[] args) {
        BaimirAPI api = new BaimirAPI();

        try {
            // Register user
            Map<String, Object> userData = new HashMap<>();
            userData.put("email", "customer@example.com");
            userData.put("password", "SecurePass123");
            userData.put("name", "John");
            userData.put("surname", "Customer");
            userData.put("role", "customer");
            userData.put("phone", "+7-777-123-4567");
            api.register(userData);

            // Login
            api.login("customer@example.com", "SecurePass123");

            // Create machine
            Map<String, Object> machineData = new HashMap<>();
            machineData.put("name", "CNC Machine Model X");
            machineData.put("type", "CNC");
            machineData.put("manufacturer", "TechCorp");
            machineData.put("model", "TC-2024");
            machineData.put("serial_number", "TC2024001");
            machineData.put("year", 2024);
            machineData.put("country", "Kazakhstan");
            machineData.put("location", "Factory Floor A");
            machineData.put("description", "High-precision CNC machine");
            JsonObject machine = api.createMachine(machineData);

            // Create repair request
            Map<String, Object> requestData = new HashMap<>();
            requestData.put("customer_id", 1);
            requestData.put("machine_id", machine.getAsJsonObject("machine").get("id").getAsInt());
            requestData.put("title", "CNC Spindle Repair");
            requestData.put("description", "Machine spindle making unusual noise");
            requestData.put("urgency", "high");
            requestData.put("priority", "high");
            requestData.put("location", "Factory Floor A");
            requestData.put("preferred_date", "2025-01-20T10:00:00Z");
            JsonObject request = api.createRequest(requestData);

            System.out.println("Request created successfully: " + request);

        } catch (IOException e) {
            System.err.println("Error: " + e.getMessage());
        }
    }
}
```

## C#

### Setup (NuGet)
```bash
dotnet add package Newtonsoft.Json
dotnet add package System.Net.Http
```

### Authentication and Basic Operations
```csharp
using System;
using System.Collections.Generic;
using System.Net.Http;
using System.Text;
using System.Threading.Tasks;
using Newtonsoft.Json;
using Newtonsoft.Json.Linq;

public class BaimirAPI
{
    private readonly HttpClient _httpClient;
    private readonly string _baseUrl;
    private string _token;

    public BaimirAPI(string baseUrl = "http://localhost:8080/api/v1")
    {
        _baseUrl = baseUrl;
        _httpClient = new HttpClient();
        _httpClient.DefaultRequestHeaders.Add("Accept", "application/json");
    }

    private async Task<JObject> MakeRequestAsync(HttpMethod method, string endpoint, object data = null)
    {
        var url = $"{_baseUrl}{endpoint}";
        var request = new HttpRequestMessage(method, url);

        if (!string.IsNullOrEmpty(_token))
        {
            request.Headers.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", _token);
        }

        if (data != null)
        {
            var json = JsonConvert.SerializeObject(data);
            request.Content = new StringContent(json, Encoding.UTF8, "application/json");
        }

        var response = await _httpClient.SendAsync(request);
        var responseContent = await response.Content.ReadAsStringAsync();

        if (!response.IsSuccessStatusCode)
        {
            var errorObj = JObject.Parse(responseContent);
            throw new Exception($"API Error: {errorObj["error"]}");
        }

        return JObject.Parse(responseContent);
    }

    public async Task<JObject> LoginAsync(string email, string password)
    {
        var loginData = new
        {
            email = email,
            password = password
        };

        var response = await MakeRequestAsync(HttpMethod.Post, "/auth/login", loginData);
        _token = response["tokens"]["access_token"].ToString();
        return response;
    }

    public async Task<JObject> RegisterAsync(object userData)
    {
        return await MakeRequestAsync(HttpMethod.Post, "/auth/register", userData);
    }

    public async Task<JObject> CreateMachineAsync(object machineData)
    {
        return await MakeRequestAsync(HttpMethod.Post, "/machines", machineData);
    }

    public async Task<JObject> CreateRequestAsync(object requestData)
    {
        return await MakeRequestAsync(HttpMethod.Post, "/requests", requestData);
    }

    public async Task<JObject> GetRequestsAsync()
    {
        return await MakeRequestAsync(HttpMethod.Get, "/requests");
    }

    public async Task<JObject> SendMessageAsync(object messageData)
    {
        return await MakeRequestAsync(HttpMethod.Post, "/messages", messageData);
    }

    public async Task<JObject> CreateOfferAsync(object offerData)
    {
        return await MakeRequestAsync(HttpMethod.Post, "/offers", offerData);
    }

    public async Task<JObject> UploadFileAsync(string filePath, string entityType, int entityId, string description)
    {
        using (var form = new MultipartFormDataContent())
        {
            var fileContent = new ByteArrayContent(System.IO.File.ReadAllBytes(filePath));
            fileContent.Headers.ContentType = new System.Net.Http.Headers.MediaTypeHeaderValue("application/octet-stream");
            form.Add(fileContent, "file", System.IO.Path.GetFileName(filePath));
            form.Add(new StringContent(entityType), "entity_type");
            form.Add(new StringContent(entityId.ToString()), "entity_id");
            form.Add(new StringContent(description), "description");

            var request = new HttpRequestMessage(HttpMethod.Post, $"{_baseUrl}/files")
            {
                Content = form
            };

            if (!string.IsNullOrEmpty(_token))
            {
                request.Headers.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", _token);
            }

            var response = await _httpClient.SendAsync(request);
            var responseContent = await response.Content.ReadAsStringAsync();

            if (!response.IsSuccessStatusCode)
            {
                var errorObj = JObject.Parse(responseContent);
                throw new Exception($"File upload failed: {errorObj["error"]}");
            }

            return JObject.Parse(responseContent);
        }
    }

    public void Dispose()
    {
        _httpClient?.Dispose();
    }
}

// Usage Example
public class Program
{
    public static async Task Main(string[] args)
    {
        var api = new BaimirAPI();

        try
        {
            // Register user
            var userData = new
            {
                email = "customer@example.com",
                password = "SecurePass123",
                name = "John",
                surname = "Customer",
                role = "customer",
                phone = "+7-777-123-4567"
            };
            await api.RegisterAsync(userData);

            // Login
            await api.LoginAsync("customer@example.com", "SecurePass123");

            // Create machine
            var machineData = new
            {
                name = "CNC Machine Model X",
                type = "CNC",
                manufacturer = "TechCorp",
                model = "TC-2024",
                serial_number = "TC2024001",
                year = 2024,
                country = "Kazakhstan",
                location = "Factory Floor A",
                description = "High-precision CNC machine"
            };
            var machine = await api.CreateMachineAsync(machineData);

            // Create repair request
            var requestData = new
            {
                customer_id = 1,
                machine_id = (int)machine["machine"]["id"],
                title = "CNC Spindle Repair",
                description = "Machine spindle making unusual noise",
                urgency = "high",
                priority = "high",
                location = "Factory Floor A",
                preferred_date = "2025-01-20T10:00:00Z"
            };
            var request = await api.CreateRequestAsync(requestData);

            Console.WriteLine($"Request created successfully: {request}");

        }
        catch (Exception e)
        {
            Console.WriteLine($"Error: {e.Message}");
        }
        finally
        {
            api.Dispose();
        }
    }
}
```

## Common Integration Patterns

### Error Handling Best Practices

1. **Always handle HTTP errors**
2. **Parse error responses for detailed messages**
3. **Implement retry logic for transient failures**
4. **Log API calls for debugging**

### Authentication Flow

1. **Register user** (if needed)
2. **Login to get access token**
3. **Store token securely**
4. **Include token in all subsequent requests**
5. **Handle token expiration and refresh**

### File Upload Considerations

1. **Check file size limits**
2. **Validate file types**
3. **Handle upload progress for large files**
4. **Implement retry for failed uploads**

### Pagination Handling

```javascript
// Example: Get all requests with pagination
async function getAllRequests(api) {
    let allRequests = [];
    let page = 1;
    let hasMore = true;

    while (hasMore) {
        const response = await api.getRequests({ page, limit: 50 });
        allRequests = allRequests.concat(response.requests);

        hasMore = response.pagination.page < response.pagination.total_pages;
        page++;
    }

    return allRequests;
}
```

### Rate Limiting Handling

```python
import time
from requests.exceptions import HTTPError

def handle_rate_limit(func):
    def wrapper(*args, **kwargs):
        max_retries = 3
        retry_count = 0

        while retry_count < max_retries:
            try:
                return func(*args, **kwargs)
            except HTTPError as e:
                if e.response.status_code == 429:
                    retry_after = int(e.response.headers.get('Retry-After', 60))
                    time.sleep(retry_after)
                    retry_count += 1
                else:
                    raise

        raise Exception("Max retries exceeded for rate limiting")

    return wrapper
```

## Testing Your Integration

### Unit Tests Example (Python)
```python
import unittest
from unittest.mock import Mock, patch
from baimir_api import BaimirAPI

class TestBaimirAPI(unittest.TestCase):
    def setUp(self):
        self.api = BaimirAPI()

    @patch('requests.Session.request')
    def test_login_success(self, mock_request):
        mock_response = Mock()
        mock_response.ok = True
        mock_response.json.return_value = {
            'success': True,
            'tokens': {'access_token': 'test_token'}
        }
        mock_request.return_value = mock_response

        result = self.api.login('test@example.com', 'password')

        self.assertEqual(self.api.token, 'test_token')
        self.assertTrue(result['success'])

    @patch('requests.Session.request')
    def test_create_machine_success(self, mock_request):
        self.api.token = 'test_token'
        mock_response = Mock()
        mock_response.ok = True
        mock_response.json.return_value = {
            'success': True,
            'machine': {'id': 1, 'name': 'Test Machine'}
        }
        mock_request.return_value = mock_response

        machine_data = {'name': 'Test Machine', 'type': 'CNC'}
        result = self.api.create_machine(machine_data)

        self.assertEqual(result['machine']['id'], 1)

if __name__ == '__main__':
    unittest.main()
```

## Support and Resources

- **API Documentation**: See `API_DOCUMENTATION.md`
- **Postman Collection**: Available on request
- **SDK Libraries**: Official SDKs coming soon
- **Support**: Contact api-support@baimir.com

---

**Note**: Replace `localhost:8080` with your actual API endpoint in production environments. Always use HTTPS in production and store API tokens securely.
```
```
