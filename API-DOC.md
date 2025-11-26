# Maintainly API Documentation

Base URL: `/api/v1`

## Response Structure

All API responses follow a standard format:

```json
{
  "success": true,
  "message": "Operation successful",
  "data": { ... }, // Optional, contains the requested data
  "error": "Error message" // Optional, present only if success is false
}
```

## Endpoints

### Users

#### Create User
Create a new user account.

- **URL**: `/users`
- **Method**: `POST`
- **Request Body**:
  ```json
  {
    "full_name": "John Doe",
    "email": "john@example.com",
    "password": "secretpassword",
    "reminder_preference_days": 7
  }
  ```
- **Response**:
  ```json
  {
    "success": true,
    "message": "User created successfully",
    "data": {
      "user_id": 1,
      "full_name": "John Doe",
      "email": "john@example.com",
      "created_at": "2023-10-27T10:00:00Z",
      "reminder_preference_days": 7
    }
  }
  ```

#### Get All Users
Retrieve a list of all users.

- **URL**: `/users`
- **Method**: `GET`
- **Response**:
  ```json
  {
    "success": true,
    "message": "Users retrieved successfully",
    "data": [
      {
        "user_id": 1,
        "full_name": "John Doe",
        "email": "john@example.com",
        "created_at": "2023-10-27T10:00:00Z",
        "reminder_preference_days": 7
      }
    ]
  }
  ```

#### Get User
Retrieve a specific user by ID.

- **URL**: `/users/:id`
- **Method**: `GET`
- **Response**:
  ```json
  {
    "success": true,
    "message": "User retrieved successfully",
    "data": {
      "user_id": 1,
      "full_name": "John Doe",
      "email": "john@example.com",
      "created_at": "2023-10-27T10:00:00Z",
      "reminder_preference_days": 7
    }
  }
  ```

#### Update User
Update user information.

- **URL**: `/users/:id`
- **Method**: `PUT`
- **Request Body**:
  ```json
  {
    "full_name": "John Doe Updated",
    "email": "john.updated@example.com",
    "reminder_preference_days": 3
  }
  ```
- **Response**:
  ```json
  {
    "success": true,
    "message": "User updated successfully"
  }
  ```

#### Delete User
Delete a user account.

- **URL**: `/users/:id`
- **Method**: `DELETE`
- **Response**:
  ```json
  {
    "success": true,
    "message": "User deleted successfully"
  }
  ```

#### Get User Assets
Retrieve all assets belonging to a user.

- **URL**: `/users/:id/assets`
- **Method**: `GET`
- **Response**:
  ```json
  {
    "success": true,
    "message": "Assets retrieved successfully",
    "data": [
      {
        "asset_id": 1,
        "user_id": 1,
        "asset_name": "Toyota Camry",
        "category": "Vehicle",
        "description": "Family car",
        "purchase_date": "2022-01-15T00:00:00Z"
      }
    ]
  }
  ```

#### Get User Service Providers
Retrieve all service providers for a user.

- **URL**: `/users/:id/providers`
- **Method**: `GET`
- **Response**:
  ```json
  {
    "success": true,
    "message": "Providers retrieved successfully",
    "data": [
      {
        "provider_id": 1,
        "user_id": 1,
        "provider_name": "Joe's Garage",
        "phone_number": "555-0123",
        "address": "123 Main St",
        "category": "Mechanic"
      }
    ]
  }
  ```

---

### Assets

#### Create Asset
Create a new asset.

- **URL**: `/assets`
- **Method**: `POST`
- **Request Body**:
  ```json
  {
    "user_id": 1,
    "asset_name": "MacBook Pro",
    "category": "Electronics",
    "description": "Work laptop",
    "purchase_date": "2023-05-20T00:00:00Z"
  }
  ```
- **Response**:
  ```json
  {
    "success": true,
    "message": "Asset created successfully",
    "data": {
      "asset_id": 2,
      "user_id": 1,
      "asset_name": "MacBook Pro",
      "category": "Electronics",
      "description": "Work laptop",
      "purchase_date": "2023-05-20T00:00:00Z"
    }
  }
  ```

#### Get All Assets
Retrieve all assets.

- **URL**: `/assets`
- **Method**: `GET`
- **Response**:
  ```json
  {
    "success": true,
    "message": "Assets retrieved successfully",
    "data": [ ... ]
  }
  ```

#### Get Asset
Retrieve a specific asset by ID.

- **URL**: `/assets/:id`
- **Method**: `GET`
- **Response**:
  ```json
  {
    "success": true,
    "message": "Asset retrieved successfully",
    "data": { ... }
  }
  ```

#### Update Asset
Update asset information.

- **URL**: `/assets/:id`
- **Method**: `PUT`
- **Request Body**:
  ```json
  {
    "user_id": 1,
    "asset_name": "MacBook Pro M2",
    "category": "Electronics",
    "description": "Upgraded work laptop",
    "purchase_date": "2023-05-20T00:00:00Z"
  }
  ```
- **Response**:
  ```json
  {
    "success": true,
    "message": "Asset updated successfully"
  }
  ```

#### Delete Asset
Delete an asset.

- **URL**: `/assets/:id`
- **Method**: `DELETE`
- **Response**:
  ```json
  {
    "success": true,
    "message": "Asset deleted successfully"
  }
  ```

#### Get Asset Tasks
Retrieve all maintenance tasks for an asset.

- **URL**: `/assets/:id/tasks`
- **Method**: `GET`
- **Response**:
  ```json
  {
    "success": true,
    "message": "Tasks retrieved successfully",
    "data": [
      {
        "task_id": 1,
        "asset_id": 2,
        "task_name": "Clean Screen",
        "frequency_days": 7,
        "last_completed_date": "2023-10-20T00:00:00Z",
        "notes": "Use microfiber cloth"
      }
    ]
  }
  ```

---

### Maintenance Tasks

#### Create Task
Create a new maintenance task.

- **URL**: `/tasks`
- **Method**: `POST`
- **Request Body**:
  ```json
  {
    "asset_id": 2,
    "task_name": "Battery Check",
    "frequency_days": 30,
    "notes": "Check cycle count"
  }
  ```
- **Response**:
  ```json
  {
    "success": true,
    "message": "Maintenance task created successfully",
    "data": {
      "task_id": 2,
      "asset_id": 2,
      "task_name": "Battery Check",
      "frequency_days": 30,
      "last_completed_date": null,
      "notes": "Check cycle count"
    }
  }
  ```

#### Get All Tasks
Retrieve all maintenance tasks.

- **URL**: `/tasks`
- **Method**: `GET`
- **Response**:
  ```json
  {
    "success": true,
    "message": "Tasks retrieved successfully",
    "data": [ ... ]
  }
  ```

#### Get Task
Retrieve a specific task by ID.

- **URL**: `/tasks/:id`
- **Method**: `GET`
- **Response**:
  ```json
  {
    "success": true,
    "message": "Task retrieved successfully",
    "data": { ... }
  }
  ```

#### Update Task
Update task information.

- **URL**: `/tasks/:id`
- **Method**: `PUT`
- **Request Body**:
  ```json
  {
    "asset_id": 2,
    "task_name": "Battery Health Check",
    "frequency_days": 60,
    "notes": "Check capacity"
  }
  ```
- **Response**:
  ```json
  {
    "success": true,
    "message": "Task updated successfully"
  }
  ```

#### Delete Task
Delete a maintenance task.

- **URL**: `/tasks/:id`
- **Method**: `DELETE`
- **Response**:
  ```json
  {
    "success": true,
    "message": "Task deleted successfully"
  }
  ```

#### Get Task Logs
Retrieve all maintenance logs for a task.

- **URL**: `/tasks/:id/logs`
- **Method**: `GET`
- **Response**:
  ```json
  {
    "success": true,
    "message": "Logs retrieved successfully",
    "data": [
      {
        "log_id": 1,
        "task_id": 2,
        "provider_id": null,
        "completion_date": "2023-10-25T00:00:00Z",
        "cost": 0,
        "log_notes": "Battery at 95%"
      }
    ]
  }
  ```

---

### Maintenance Logs

#### Create Log
Create a new maintenance log entry. This also updates the `last_completed_date` of the associated task.

- **URL**: `/logs`
- **Method**: `POST`
- **Request Body**:
  ```json
  {
    "task_id": 2,
    "provider_id": 1,
    "completion_date": "2023-10-27T10:00:00Z",
    "cost": 50.00,
    "log_notes": "Replaced battery"
  }
  ```
- **Response**:
  ```json
  {
    "success": true,
    "message": "Maintenance log created successfully",
    "data": {
      "log_id": 2,
      "task_id": 2,
      "provider_id": 1,
      "completion_date": "2023-10-27T10:00:00Z",
      "cost": 50.00,
      "log_notes": "Replaced battery"
    }
  }
  ```

#### Get All Logs
Retrieve all maintenance logs.

- **URL**: `/logs`
- **Method**: `GET`
- **Response**:
  ```json
  {
    "success": true,
    "message": "Logs retrieved successfully",
    "data": [ ... ]
  }
  ```

#### Get Log
Retrieve a specific log by ID.

- **URL**: `/logs/:id`
- **Method**: `GET`
- **Response**:
  ```json
  {
    "success": true,
    "message": "Log retrieved successfully",
    "data": { ... }
  }
  ```

#### Update Log
Update log information.

- **URL**: `/logs/:id`
- **Method**: `PUT`
- **Request Body**:
  ```json
  {
    "task_id": 2,
    "provider_id": 1,
    "completion_date": "2023-10-27T10:00:00Z",
    "cost": 55.00,
    "log_notes": "Replaced battery and cleaned contacts"
  }
  ```
- **Response**:
  ```json
  {
    "success": true,
    "message": "Log updated successfully"
  }
  ```

#### Delete Log
Delete a maintenance log.

- **URL**: `/logs/:id`
- **Method**: `DELETE`
- **Response**:
  ```json
  {
    "success": true,
    "message": "Log deleted successfully"
  }
  ```

---

### Service Providers

#### Create Provider
Create a new service provider.

- **URL**: `/providers`
- **Method**: `POST`
- **Request Body**:
  ```json
  {
    "user_id": 1,
    "provider_name": "Tech Fix",
    "phone_number": "555-9999",
    "address": "456 Tech Blvd",
    "category": "Electronics Repair"
  }
  ```
- **Response**:
  ```json
  {
    "success": true,
    "message": "Service provider created successfully",
    "data": {
      "provider_id": 2,
      "user_id": 1,
      "provider_name": "Tech Fix",
      "phone_number": "555-9999",
      "address": "456 Tech Blvd",
      "category": "Electronics Repair"
    }
  }
  ```

#### Get All Providers
Retrieve all service providers.

- **URL**: `/providers`
- **Method**: `GET`
- **Response**:
  ```json
  {
    "success": true,
    "message": "Providers retrieved successfully",
    "data": [ ... ]
  }
  ```

#### Get Provider
Retrieve a specific provider by ID.

- **URL**: `/providers/:id`
- **Method**: `GET`
- **Response**:
  ```json
  {
    "success": true,
    "message": "Provider retrieved successfully",
    "data": { ... }
  }
  ```

#### Update Provider
Update provider information.

- **URL**: `/providers/:id`
- **Method**: `PUT`
- **Request Body**:
  ```json
  {
    "user_id": 1,
    "provider_name": "Tech Fix Inc.",
    "phone_number": "555-9999",
    "address": "456 Tech Blvd, Suite 100",
    "category": "Electronics Repair"
  }
  ```
- **Response**:
  ```json
  {
    "success": true,
    "message": "Provider updated successfully"
  }
  ```

#### Delete Provider
Delete a service provider.

- **URL**: `/providers/:id`
- **Method**: `DELETE`
- **Response**:
  ```json
  {
    "success": true,
    "message": "Provider deleted successfully"
  }
  ```

---

### Maintenance Management

#### Get Upcoming Maintenance
Get upcoming maintenance tasks.

- **URL**: `/maintenance/upcoming`
- **Method**: `GET`
- **Query Parameters**:
  - `days` (optional): Number of days to look ahead (default: 30)
- **Response**:
  ```json
  {
    "success": true,
    "message": "Upcoming maintenance tasks retrieved",
    "data": [
      {
        "task": {
          "task_id": 2,
          "asset_id": 2,
          "task_name": "Battery Check",
          "frequency_days": 30,
          "last_completed_date": "2023-09-27T00:00:00Z",
          "notes": "Check cycle count"
        },
        "status": "upcoming",
        "days_until": 5,
        "next_due": "2023-10-27",
        "is_overdue": false
      }
    ]
  }
  ```
