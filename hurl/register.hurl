POST http://localhost:5000/query
Content-Type: application/json

{
  "query": "mutation Register($input: RegisterInput!) { registerUser(input: $input) { status message data { id firstname lastname email } } }",
  "variables": {
    "input": {
      "firstname": "John",
      "lastname": "Doe",
      "email": "john.doe@example.com",
      "password": "securepassword",
      "confirm_password": "securepassword"
    }
  }
}
