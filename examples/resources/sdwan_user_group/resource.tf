resource "sdwan_user_group" "example" {
  name              = "tf_user_group_1"
  description       = "My user group 1"
  max_user_sessions = 10
  tasks = [
    {
      feature    = "Alarms"
      permission = "read"
    }
  ]
}
