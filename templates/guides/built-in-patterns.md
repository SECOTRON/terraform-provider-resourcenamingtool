---
page_title: "Built-in naming patterns"
description: |-
  Naming patterns that ship with the provider.
---

# Built-in naming patterns

A pattern of your own under `patterns` for the same resource type wins over the built-in one. Each pattern was
checked with sample values against the vendor's published naming rule, except those under Not verified.

## Azure

| Resource type                     | Pattern                                                         |
| --------------------------------- | --------------------------------------------------------------- |
| `azurerm_resource_group`          | `rg-{basename}-{environment:short}-{region:short}`              |
| `azurerm_virtual_network`         | `vnet-{basename}-{environment:short}-{region:short}`            |
| `azurerm_subnet`                  | `snet-{basename}-{environment:short}[-{instance}]`              |
| `azurerm_network_security_group`  | `nsg-{basename}-{environment:short}-{region:short}`             |
| `azurerm_route_table`             | `rt-{basename}-{environment:short}-{region:short}`              |
| `azurerm_virtual_machine`         | `vm-{basename}-{environment:short}-{region:short}[-{instance}]` |
| `azurerm_availability_set`        | `avs-{basename}-{environment:short}-{region:short}`             |
| `azurerm_vm_scale_set`            | `vmss-{basename}-{environment:short}-{region:short}`            |
| `azurerm_kubernetes_cluster`      | `aks-{basename}-{environment:short}-{region:short}`             |
| `azurerm_storage_account`         | `{basename}{environment:char}{region:char}[{instance}]`         |
| `azurerm_storage_container`       | `sc-{basename}-{environment:short}`                             |
| `azurerm_sql_server`              | `sql-{basename}-{environment:short}-{region:short}`             |
| `azurerm_sql_database`            | `sqldb-{basename}-{environment:short}`                          |
| `azurerm_cosmosdb_account`        | `cosmos-{basename}-{environment:short}-{region:short}`          |
| `azurerm_mysql_server`            | `mysql-{basename}-{environment:short}-{region:short}`           |
| `azurerm_postgresql_server`       | `psql-{basename}-{environment:short}-{region:short}`            |
| `azurerm_app_service`             | `app-{basename}-{environment:short}-{region:short}`             |
| `azurerm_app_service_plan`        | `plan-{basename}-{environment:short}-{region:short}`            |
| `azurerm_function_app`            | `func-{basename}-{environment:short}-{region:short}`            |
| `azurerm_key_vault`               | `kv-{basename}-{environment:short}-{region:short}`              |
| `azurerm_servicebus_namespace`    | `sb-{basename}-{environment:short}-{region:short}`              |
| `azurerm_eventhub_namespace`      | `evh-{basename}-{environment:short}-{region:short}`             |
| `azurerm_eventgrid_topic`         | `evg-{basename}-{environment:short}-{region:short}`             |
| `azurerm_logic_app_workflow`      | `logic-{basename}-{environment:short}`                          |
| `azurerm_container_registry`      | `acr{basename}{environment:char}{region:char}`                  |
| `azurerm_container_group`         | `aci-{basename}-{environment:short}`                            |
| `azurerm_log_analytics_workspace` | `log-{basename}-{environment:short}-{region:short}`             |
| `azurerm_application_insights`    | `appi-{basename}-{environment:short}-{region:short}`            |
| `azurerm_public_ip`               | `pip-{basename}-{environment:short}-{region:short}`             |
| `azurerm_lb`                      | `lb-{basename}-{environment:short}-{region:short}`              |
| `azurerm_application_gateway`     | `agw-{basename}-{environment:short}-{region:short}`             |
| `azurerm_network_interface`       | `nic-{basename}-{environment:short}`                            |
| `azurerm_private_endpoint`        | `pe-{basename}-{environment:short}`                             |
| `azurerm_user_assigned_identity`  | `id-{basename}-{environment:short}-{region:short}`              |
| `azurerm_monitor_action_group`    | `ag-{basename}-{environment:short}`                             |
| `azurerm_monitor_metric_alert`    | `ar-{basename}-{environment:short}`                             |

## AWS

| Resource type            | Pattern                                                           |
| ------------------------ | ----------------------------------------------------------------- |
| `aws_ec2_instance`       | `ec2-{basename}-{environment:short}-{region:short}[-{instance}]`  |
| `aws_auto_scaling_group` | `asg-{basename}-{environment:short}-{region:short}`               |
| `aws_launch_template`    | `lt-{basename}-{environment:short}-{region:short}`                |
| `aws_s3_bucket`          | `{basename}-{environment:short}-{region:short}[-{instance}]`      |
| `aws_efs_file_system`    | `efs-{basename}-{environment:short}-{region:short}`               |
| `aws_rds_instance`       | `rds-{basename}-{environment:short}-{region:short}`               |
| `aws_rds_cluster`        | `rdsc-{basename}-{environment:short}-{region:short}`              |
| `aws_dynamodb_table`     | `ddb-{basename}-{environment:short}-{region:short}`               |
| `aws_elasticache`        | `ec-{basename}-{environment:short}-{region:short}`                |
| `aws_vpc`                | `vpc-{basename}-{environment:short}-{region:short}`               |
| `aws_subnet`             | `snet-{basename}-{environment:short}-{region:short}[-{instance}]` |
| `aws_security_group`     | `secgrp-{basename}-{environment:short}-{region:short}`            |
| `aws_route_table`        | `rt-{basename}-{environment:short}-{region:short}`                |
| `aws_elastic_ip`         | `eip-{basename}-{environment:short}`                              |
| `aws_nat_gateway`        | `nat-{basename}-{environment:short}-{region:short}`               |
| `aws_load_balancer`      | `lb-{basename}-{environment:short}-{region:short}`                |
| `aws_target_group`       | `tg-{basename}-{environment:short}-{region:short}`                |
| `aws_lambda_function`    | `lambda-{basename}-{environment:short}-{region:short}`            |
| `aws_layer`              | `layer-{basename}-{environment:short}-{region:short}`             |
| `aws_ecr_repository`     | `ecr-{basename}-{environment:short}-{region:short}`               |
| `aws_ecs_cluster`        | `ecs-{basename}-{environment:short}-{region:short}`               |
| `aws_eks_cluster`        | `eks-{basename}-{environment:short}-{region:short}`               |
| `aws_iam_role`           | `role-{basename}-{environment:short}`                             |
| `aws_iam_policy`         | `pol-{basename}-{environment:short}`                              |
| `aws_iam_user`           | `usr-{basename}-{environment:short}`                              |
| `aws_iam_group`          | `grp-{basename}-{environment:short}`                              |
| `aws_cloudwatch_alarm`   | `cwa-{basename}-{environment:short}`                              |
| `aws_log_group`          | `log-{basename}-{environment:short}`                              |
| `aws_sns_topic`          | `sns-{basename}-{environment:short}-{region:short}`               |
| `aws_sqs_queue`          | `sqs-{basename}-{environment:short}-{region:short}`               |
| `aws_api_gateway`        | `api-{basename}-{environment:short}-{region:short}`               |
| `aws_step_function`      | `sf-{basename}-{environment:short}-{region:short}`                |
| `aws_cloudfront`         | `cf-{basename}-{environment:short}`                               |
| `aws_hosted_zone`        | `hz-{basename}-{environment:short}`                               |
| `aws_record_set`         | `rs-{basename}-{environment:short}`                               |

## Google Cloud

| Resource type                            | Pattern                                                         |
| ---------------------------------------- | --------------------------------------------------------------- |
| `google_compute_instance`                | `vm-{basename}-{environment:short}-{region:short}[-{instance}]` |
| `google_compute_instance_group`          | `ig-{basename}-{environment:short}-{region:short}`              |
| `google_compute_instance_template`       | `it-{basename}-{environment:short}-{region:short}`              |
| `google_compute_disk`                    | `disk-{basename}-{environment:short}-{region:short}`            |
| `google_compute_snapshot`                | `snap-{basename}-{environment:short}-{region:short}`            |
| `google_compute_image`                   | `img-{basename}-{environment:short}`                            |
| `google_container_cluster`               | `gke-{basename}-{environment:short}-{region:short}`             |
| `google_container_node_pool`             | `np-{basename}-{environment:short}-{region:short}`              |
| `google_storage_bucket`                  | `{basename}-{environment:short}-{region:short}`                 |
| `google_filestore_instance`              | `fs-{basename}-{environment:short}-{region:short}`              |
| `google_compute_network`                 | `vpc-{basename}-{environment:short}`                            |
| `google_compute_subnetwork`              | `subnet-{basename}-{environment:short}-{region:short}`          |
| `google_compute_firewall`                | `fw-{basename}-{environment:short}`                             |
| `google_compute_router`                  | `router-{basename}-{environment:short}-{region:short}`          |
| `google_compute_address`                 | `addr-{basename}-{environment:short}-{region:short}`            |
| `google_compute_global_address`          | `gaddr-{basename}-{environment:short}`                          |
| `google_compute_forwarding_rule`         | `fr-{basename}-{environment:short}-{region:short}`              |
| `google_compute_target_http_proxy`       | `http-proxy-{basename}-{environment:short}`                     |
| `google_compute_target_https_proxy`      | `https-proxy-{basename}-{environment:short}`                    |
| `google_compute_ssl_certificate`         | `cert-{basename}-{environment:short}`                           |
| `google_compute_url_map`                 | `url-map-{basename}-{environment:short}`                        |
| `google_compute_backend_service`         | `bes-{basename}-{environment:short}`                            |
| `google_sql_database_instance`           | `sql-{basename}-{environment:short}-{region:short}`             |
| `google_sql_database`                    | `db-{basename}-{environment:short}`                             |
| `google_bigtable_instance`               | `bt-{basename}-{environment:short}-{region:short}`              |
| `google_bigtable_table`                  | `bt-tbl-{basename}-{environment:short}`                         |
| `google_spanner_instance`                | `spanner-{basename}-{environment:short}`                        |
| `google_spanner_database`                | `spanner-db-{basename}-{environment:short}`                     |
| `google_firestore_database`              | `fs-db-{basename}-{environment:short}`                          |
| `google_cloudfunctions_function`         | `func-{basename}-{environment:short}-{region:short}`            |
| `google_cloud_run_service`               | `run-{basename}-{environment:short}-{region:short}`             |
| `google_app_engine_application`          | `app-{basename}-{environment:short}`                            |
| `google_app_engine_standard_app_version` | `app-{basename}-{environment:short}-{version}`                  |
| `google_bigquery_dataset`                | `bq_ds_{basename}_{environment:short}`                          |
| `google_bigquery_table`                  | `bq-tbl-{basename}-{environment:short}`                         |
| `google_dataflow_job`                    | `df-{basename}-{environment:short}`                             |
| `google_dataproc_cluster`                | `dp-{basename}-{environment:short}-{region:short}`              |
| `google_pubsub_topic`                    | `ps-topic-{basename}-{environment:short}`                       |
| `google_pubsub_subscription`             | `ps-sub-{basename}-{environment:short}`                         |
| `google_service_account`                 | `sa-{basename}-{environment:short}`                             |
| `google_project_iam_custom_role`         | `role_{basename}_{environment:short}`                           |
| `google_kms_key_ring`                    | `kr-{basename}-{environment:short}-{region:short}`              |
| `google_kms_crypto_key`                  | `kms-{basename}-{environment:short}`                            |
| `google_secret_manager_secret`           | `secret-{basename}-{environment:short}`                         |
| `google_monitoring_alert_policy`         | `alert-{basename}-{environment:short}`                          |
| `google_logging_metric`                  | `log-{basename}-{environment:short}`                            |
| `google_monitoring_notification_channel` | `notif-{basename}-{environment:short}`                          |
| `google_monitoring_dashboard`            | `dash-{basename}-{environment:short}`                           |

## Keys that are not Terraform resource type names

A key is only a lookup name: `resource_type` does not have to match a Terraform resource. These built-in keys
differ from the current provider's resource type: `aws_ec2_instance`, `aws_auto_scaling_group`,
`aws_rds_instance`, `aws_elasticache`, `aws_elastic_ip`, `aws_load_balancer`, `aws_target_group`, `aws_layer`,
`aws_cloudwatch_alarm`, `aws_log_group`, `aws_api_gateway`, `aws_step_function`, `aws_cloudfront`,
`aws_hosted_zone`, `aws_record_set` and `azurerm_vm_scale_set`.

## Limits of the check

The check uses short sample values. A long `basename`, or one with characters the cloud does not allow, still
gives an invalid name. A virtual machine name over 15 characters is a valid Azure resource name but too long for
a Windows computer name.

## Not verified

No published naming rule was found for these keys:

- `aws_api_gateway`
- `aws_cloudfront`
- `aws_launch_template`
- `google_app_engine_application`
- `google_container_node_pool`
- `google_monitoring_alert_policy`
- `google_monitoring_dashboard`
- `google_monitoring_notification_channel`
- `google_sql_database`
