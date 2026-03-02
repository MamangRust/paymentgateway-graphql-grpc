
POST http://localhost:5000/query
Content-Type: application/json

{
  "query": "mutation Login($input: LoginInput!) { loginUser(input: $input) { status message data { access_token refresh_token } } }",
  "variables": {
    "input": {
      "email": "john.doe@example.com",
      "password": "securepassword"
    }
  }
}

