resource "hetrixtools_blacklist_monitor" "mx" {
  target          = "mail.example.com"
  label           = "mail"
  contact_list_id = data.hetrixtools_contact_lists.default.lists[0].id
}
