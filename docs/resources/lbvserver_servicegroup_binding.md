---
subcategory: "Load Balancing"
---

# Resource: lbvserver\_servicegroup\_binding

This resource is used to bind a servicegroup to a load balancing virtual server.


## Example usage

```hcl
resource "citrixadc_lbvserver" "tf_lbvserver" {
  ipv46       = "10.10.10.33"
  name        = "tf_lbvserver"
  port        = 80
  servicetype = "HTTP"
}

resource "citrixadc_servicegroup" "tf_servicegroup" {
    servicegroupname = "tf_servicegroup"
    servicetype  = "HTTP"
}

resource "citrixadc_lbvserver_servicegroup_binding" "tf_binding" {
  name = citrixadc_lbvserver.tf_lbvserver.name
  servicegroupname = citrixadc_servicegroup.tf_servicegroup.servicegroupname
}
```


## Argument Reference

~> **NOTE:** NetScaler cannot update a binding in place, so changing any argument replaces the binding (unbind, then bind). Removing `order` or `servicename` from the configuration keeps the current value.

* `servicegroupname` - (Required) The service group name bound to the selected load balancing virtual server.
* `name` - (Required) Name for the virtual server. Must begin with an ASCII alphanumeric or underscore (\_) character, and must contain only ASCII alphanumeric, underscore, hash (#), period (.), space, colon (:), at sign (@), equal sign (=), and hyphen (-) characters. Can be changed after the virtual server is created.  CLI Users: If the name includes one or more spaces, enclose the name in double or single quotation marks (for example, "my vserver" or 'my vserver').
* `order` - (Optional) Order number to be assigned to the service when it is bound to the lb vserver..
* `servicename` - (Optional) Service to bind to the virtual server.
* `weight` - (Optional) Integer specifying the weight of the service. A larger number specifies a greater weight. Defines the capacity of the service relative to the other services in the load balancing configuration. Determines the priority given to the service in load balancing decisions.


## Attribute Reference

In addition to the arguments, the following attributes are available:

* `id` - The id of the lbvserver\_servicegroup\_binding. It is the concatenation of the name and servicegroupname attributes separated by a comma.


## Import

A lbvserver\_servicegroup\_binding can be imported using its id.

```shell
terraform import citrixadc_lbvserver_servicegroup_binding.tf_binding tf_lbvserver,tf_servicegroupname
```

