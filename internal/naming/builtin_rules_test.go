// Copyright Thomas Geens 2025, 2026
// SPDX-License-Identifier: MIT

package naming

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// Each rule comes from the vendor page in source, read on 2026-12-29. An empty re means no published rule was found.
type cloudRule struct {
	re       string
	min, max int
	reserved string // forbidden prefix
	source   string
}

var cloudRules = map[string]cloudRule{
	"aws_api_gateway":                        {re: ``, min: 0, max: 0, source: `https://docs.aws.amazon.com/apigateway/latest/api/API_CreateRestApi.html`},
	"aws_auto_scaling_group":                 {re: `^[\x21-\x39\x3b-\x7e]{1,255}$`, min: 1, max: 255, source: `https://docs.aws.amazon.com/autoscaling/ec2/APIReference/API_CreateAutoScalingGroup.html`},
	"aws_cloudfront":                         {re: ``, min: 0, max: 0, source: `https://docs.aws.amazon.com/cloudfront/latest/APIReference/API_DistributionConfig.html`},
	"aws_cloudwatch_alarm":                   {re: `^[^\x00-\x1f\x7f]{1,255}$`, min: 1, max: 255, source: `https://docs.aws.amazon.com/AmazonCloudWatch/latest/APIReference/API_PutMetricAlarm.html`},
	"aws_dynamodb_table":                     {re: `^[A-Za-z0-9_.-]{3,255}$`, min: 3, max: 255, source: `https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/HowItWorks.NamingRulesDataTypes.html`},
	"aws_ec2_instance":                       {re: `^.{0,256}$`, min: 0, max: 256, source: `https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/Using_Tags.html`},
	"aws_ecr_repository":                     {re: `^[a-z](?:[a-z0-9]*(?:(?:\.|_|__|-+)[a-z0-9]+)*)(?:/[a-z0-9]+(?:(?:\.|_|__|-+)[a-z0-9]+)*)*$`, min: 2, max: 256, source: `https://docs.aws.amazon.com/AmazonECR/latest/APIReference/API_CreateRepository.html`},
	"aws_ecs_cluster":                        {re: `^[A-Za-z0-9_-]{1,255}$`, min: 1, max: 255, source: `https://docs.aws.amazon.com/AmazonECS/latest/APIReference/API_CreateCluster.html`},
	"aws_efs_file_system":                    {re: `^[\p{L}\p{Z}\p{N}_.:/=+\-@]{0,256}$`, min: 0, max: 256, source: `https://docs.aws.amazon.com/efs/latest/ug/API_CreateFileSystem.html`},
	"aws_eks_cluster":                        {re: `^[0-9A-Za-z][A-Za-z0-9_-]{0,99}$`, min: 1, max: 100, source: `https://docs.aws.amazon.com/eks/latest/APIReference/API_CreateCluster.html`},
	"aws_elastic_ip":                         {re: `^.{0,256}$`, min: 0, max: 256, source: `https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/Using_Tags.html`},
	"aws_elasticache":                        {re: `^[A-Za-z](?:-?[A-Za-z0-9])*$`, min: 1, max: 50, source: `https://docs.aws.amazon.com/AmazonElastiCache/latest/APIReference/API_CreateCacheCluster.html`},
	"aws_hosted_zone":                        {re: `^(?:[!-\-/-~]{1,63}\.)*[!-\-/-~]{1,63}\.?$`, min: 1, max: 255, source: `https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/DomainNameFormat.html`},
	"aws_iam_group":                          {re: `^[A-Za-z0-9_+=,.@-]{1,128}$`, min: 1, max: 128, source: `https://docs.aws.amazon.com/IAM/latest/APIReference/API_CreateGroup.html`},
	"aws_iam_policy":                         {re: `^[A-Za-z0-9_+=,.@-]{1,128}$`, min: 1, max: 128, source: `https://docs.aws.amazon.com/IAM/latest/APIReference/API_CreatePolicy.html`},
	"aws_iam_role":                           {re: `^[A-Za-z0-9_+=,.@-]{1,64}$`, min: 1, max: 64, source: `https://docs.aws.amazon.com/IAM/latest/APIReference/API_CreateRole.html`},
	"aws_iam_user":                           {re: `^[A-Za-z0-9_+=,.@-]{1,64}$`, min: 1, max: 64, source: `https://docs.aws.amazon.com/IAM/latest/APIReference/API_CreateUser.html`},
	"aws_lambda_function":                    {re: `^[A-Za-z0-9_-]{1,64}$`, min: 1, max: 64, source: `https://docs.aws.amazon.com/lambda/latest/api/API_CreateFunction.html`},
	"aws_launch_template":                    {re: ``, min: 0, max: 0, source: `https://docs.aws.amazon.com/AWSEC2/latest/APIReference/API_CreateLaunchTemplate.html`},
	"aws_layer":                              {re: `^[A-Za-z0-9_-]{1,140}$`, min: 1, max: 140, source: `https://docs.aws.amazon.com/lambda/latest/api/API_PublishLayerVersion.html`},
	"aws_load_balancer":                      {re: `^[A-Za-z0-9](?:[A-Za-z0-9-]{0,30}[A-Za-z0-9])?$`, min: 1, max: 32, source: `https://docs.aws.amazon.com/elasticloadbalancing/latest/APIReference/API_CreateLoadBalancer.html`},
	"aws_log_group":                          {re: `^[A-Za-z0-9_./#-]{1,512}$`, min: 1, max: 512, reserved: "aws/", source: `https://docs.aws.amazon.com/AmazonCloudWatchLogs/latest/APIReference/API_CreateLogGroup.html`},
	"aws_nat_gateway":                        {re: `^.{0,256}$`, min: 0, max: 256, source: `https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/Using_Tags.html`},
	"aws_rds_cluster":                        {re: `^[A-Za-z](?:-?[A-Za-z0-9])*$`, min: 1, max: 63, source: `https://docs.aws.amazon.com/AmazonRDS/latest/APIReference/API_CreateDBCluster.html`},
	"aws_rds_instance":                       {re: `^[A-Za-z](?:-?[A-Za-z0-9])*$`, min: 1, max: 63, source: `https://docs.aws.amazon.com/AmazonRDS/latest/APIReference/API_CreateDBInstance.html`},
	"aws_record_set":                         {re: `^(?:[!-\-/-~]{1,63}\.)*[!-\-/-~]{1,63}\.?$`, min: 1, max: 255, source: `https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/DomainNameFormat.html`},
	"aws_route_table":                        {re: `^.{0,256}$`, min: 0, max: 256, source: `https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/Using_Tags.html`},
	"aws_s3_bucket":                          {re: `^[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]$`, min: 3, max: 63, source: `https://docs.aws.amazon.com/AmazonS3/latest/userguide/bucketnamingrules.html`},
	"aws_security_group":                     {re: `^[a-zA-Z0-9 ._\-:/()#,@\[\]+=&;{}!$*]{1,255}$`, min: 1, max: 255, reserved: "sg-", source: `https://docs.aws.amazon.com/AWSEC2/latest/APIReference/API_CreateSecurityGroup.html`},
	"aws_sns_topic":                          {re: `^(?:[A-Za-z0-9_-]{1,256}|[A-Za-z0-9_-]{1,251}\.fifo)$`, min: 1, max: 256, source: `https://docs.aws.amazon.com/sns/latest/api/API_CreateTopic.html`},
	"aws_sqs_queue":                          {re: `^(?:[A-Za-z0-9_-]{1,80}|[A-Za-z0-9_-]{1,75}\.fifo)$`, min: 1, max: 80, source: `https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_CreateQueue.html`},
	"aws_step_function":                      {re: "^[^\\s<>{}\\[\\]?*\\\"#%\\\\^|~`$&,;:/\\x00-\\x1f\\x7f-\\x{9f}\\x{fffe}\\x{ffff}]{1,80}$", min: 1, max: 80, source: `https://docs.aws.amazon.com/step-functions/latest/apireference/API_CreateStateMachine.html`},
	"aws_subnet":                             {re: `^.{0,256}$`, min: 0, max: 256, source: `https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/Using_Tags.html`},
	"aws_target_group":                       {re: `^[A-Za-z0-9](?:[A-Za-z0-9-]{0,30}[A-Za-z0-9])?$`, min: 1, max: 32, source: `https://docs.aws.amazon.com/elasticloadbalancing/latest/APIReference/API_CreateTargetGroup.html`},
	"aws_vpc":                                {re: `^.{0,256}$`, min: 0, max: 256, source: `https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/Using_Tags.html`},
	"azurerm_app_service":                    {re: `^[\p{L}\p{N}][\p{L}\p{N}-]{0,58}[\p{L}\p{N}]$`, min: 2, max: 60, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_app_service_plan":               {re: `^[\p{L}\p{N}-]{1,60}$`, min: 1, max: 60, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_application_gateway":            {re: `^[A-Za-z0-9](?:[A-Za-z0-9_.-]{0,78}[A-Za-z0-9_])?$`, min: 1, max: 80, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_application_insights":           {re: `^[^%&\\?/\p{Cc}]{0,259}[^%&\\?/\p{Cc}. ]$`, min: 1, max: 260, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_availability_set":               {re: `^[A-Za-z0-9](?:[A-Za-z0-9_.-]{0,78}[A-Za-z0-9_])?$`, min: 1, max: 80, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_container_group":                {re: `^[a-z0-9](?:-?[a-z0-9])*$`, min: 1, max: 63, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_container_registry":             {re: `^[A-Za-z0-9]{5,50}$`, min: 5, max: 50, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_cosmosdb_account":               {re: `^[a-z0-9][a-z0-9-]{2,43}$`, min: 3, max: 44, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_eventgrid_topic":                {re: `^[A-Za-z0-9-]{3,50}$`, min: 3, max: 50, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_eventhub_namespace":             {re: `^[A-Za-z][A-Za-z0-9-]{4,48}[A-Za-z0-9]$`, min: 6, max: 50, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_function_app":                   {re: `^[\p{L}\p{N}][\p{L}\p{N}-]{0,58}[\p{L}\p{N}]$`, min: 2, max: 60, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_key_vault":                      {re: `^[A-Za-z](?:-?[A-Za-z0-9])*$`, min: 3, max: 24, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_kubernetes_cluster":             {re: `^[A-Za-z0-9](?:[A-Za-z0-9_-]{0,61}[A-Za-z0-9])?$`, min: 1, max: 63, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_lb":                             {re: `^[A-Za-z0-9](?:[A-Za-z0-9_.-]{0,78}[A-Za-z0-9_])?$`, min: 1, max: 80, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_log_analytics_workspace":        {re: `^[A-Za-z0-9][A-Za-z0-9-]{2,61}[A-Za-z0-9]$`, min: 4, max: 63, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_logic_app_workflow":             {re: `^[A-Za-z0-9_.()-]{1,43}$`, min: 1, max: 43, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_monitor_action_group":           {re: `^[^:<>+/&%\\?|\p{Cc}]{0,259}[^:<>+/&%\\?|\p{Cc}. ]$`, min: 1, max: 260, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_monitor_metric_alert":           {re: `^[^*#&+:<>?@%{}\\/|\p{Cc}]{0,259}[^*#&+:<>?@%{}\\/|\p{Cc}. ]$`, min: 1, max: 260, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_mysql_server":                   {re: `^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$`, min: 3, max: 63, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_network_interface":              {re: `^[A-Za-z0-9](?:[A-Za-z0-9_.-]{0,78}[A-Za-z0-9_])?$`, min: 1, max: 80, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_network_security_group":         {re: `^[A-Za-z0-9](?:[A-Za-z0-9_.-]{0,78}[A-Za-z0-9_])?$`, min: 1, max: 80, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_postgresql_server":              {re: `^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$`, min: 3, max: 63, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_private_endpoint":               {re: `^[A-Za-z0-9](?:[A-Za-z0-9_.-]{0,62}[A-Za-z0-9_])$`, min: 2, max: 64, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_public_ip":                      {re: `^[A-Za-z0-9](?:[A-Za-z0-9_.-]{0,78}[A-Za-z0-9_])?$`, min: 1, max: 80, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_resource_group":                 {re: `^[\p{L}\p{Nd}_.()-]{0,89}[\p{L}\p{Nd}_()-]$`, min: 1, max: 90, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_route_table":                    {re: `^[A-Za-z0-9](?:[A-Za-z0-9_.-]{0,78}[A-Za-z0-9_])?$`, min: 1, max: 80, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_servicebus_namespace":           {re: `^[A-Za-z][A-Za-z0-9-]{4,48}[A-Za-z0-9]$`, min: 6, max: 50, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_sql_database":                   {re: `^[^<>*%&:\\/?\p{Cc}]{0,127}[^<>*%&:\\/?\p{Cc}. ]$`, min: 1, max: 128, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_sql_server":                     {re: `^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`, min: 1, max: 63, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_storage_account":                {re: `^[a-z0-9]{3,24}$`, min: 3, max: 24, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_storage_container":              {re: `^[a-z0-9](?:-?[a-z0-9])*$`, min: 3, max: 63, source: `https://learn.microsoft.com/en-us/rest/api/storageservices/naming-and-referencing-containers--blobs--and-metadata`},
	"azurerm_subnet":                         {re: `^[A-Za-z0-9](?:[A-Za-z0-9_.-]{0,78}[A-Za-z0-9_])?$`, min: 1, max: 80, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_user_assigned_identity":         {re: `^[A-Za-z0-9][A-Za-z0-9_-]{2,127}$`, min: 3, max: 128, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_virtual_machine":                {re: `^[^\s\p{Z}\p{Cc}~!@#$%^&*()=+_\[\]{}\\|;:.'\x22,<>/?](?:[^\s\p{Z}\p{Cc}~!@#$%^&*()=+_\[\]{}\\|;:.'\x22,<>/?]{0,62}[^\s\p{Z}\p{Cc}~!@#$%^&*()=+_\[\]{}\\|;:.'\x22,<>/?-])?$`, min: 1, max: 64, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_virtual_network":                {re: `^[A-Za-z0-9](?:[A-Za-z0-9_.-]{0,62}[A-Za-z0-9_])$`, min: 2, max: 64, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"azurerm_vm_scale_set":                   {re: `^[^\s\p{Z}\p{Cc}~!@#$%^&*()=+_\[\]{}\\|;:.'\x22,<>/?](?:[^\s\p{Z}\p{Cc}~!@#$%^&*()=+_\[\]{}\\|;:.'\x22,<>/?]{0,62}[^\s\p{Z}\p{Cc}~!@#$%^&*()=+_\[\]{}\\|;:.'\x22,<>/?-])?$`, min: 1, max: 64, source: `https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules`},
	"google_app_engine_application":          {re: ``, min: 0, max: 0, source: `https://docs.cloud.google.com/appengine/docs/admin-api/reference/rest/v1/apps/create`},
	"google_app_engine_standard_app_version": {re: `^[a-z0-9]([-a-z0-9]{0,61}[a-z0-9])?$`, min: 1, max: 63, source: `https://docs.cloud.google.com/appengine/docs/standard/reference/app-yaml`},
	"google_bigquery_dataset":                {re: `^[A-Za-z0-9_]+$`, min: 1, max: 1024, source: `https://docs.cloud.google.com/bigquery/docs/datasets`},
	"google_bigquery_table":                  {re: `^[\p{L}\p{M}\p{N}\p{Pc}\p{Pd}\p{Zs}]+$`, min: 1, max: 1024, source: `https://docs.cloud.google.com/bigquery/docs/tables`},
	"google_bigtable_instance":               {re: `^[a-z][-a-z0-9]{4,31}[a-z0-9]$`, min: 6, max: 33, source: `https://docs.cloud.google.com/bigtable/docs/reference/admin/rest/v2/projects.instances`},
	"google_bigtable_table":                  {re: `^[_a-zA-Z0-9][-_.a-zA-Z0-9]{0,49}$`, min: 1, max: 50, source: `https://docs.cloud.google.com/bigtable/docs/reference/admin/rest/v2/projects.instances.tables`},
	"google_cloud_run_service":               {re: `^[a-z]([-a-z0-9]{0,47}[a-z0-9])?$`, min: 1, max: 49, source: `https://docs.cloud.google.com/run/docs/reference/rest/v2/projects.locations.services/create`},
	"google_cloudfunctions_function":         {re: `^[a-zA-Z]([-_a-zA-Z0-9]{0,61}[a-zA-Z0-9])?$`, min: 1, max: 63, source: `https://docs.cloud.google.com/functions/docs/deploy`},
	"google_compute_address":                 {re: `^[a-z]([-a-z0-9]{0,61}[a-z0-9])?$`, min: 1, max: 63, source: `https://docs.cloud.google.com/compute/docs/reference/rest/v1/addresses/insert`},
	"google_compute_backend_service":         {re: `^[a-z]([-a-z0-9]{0,61}[a-z0-9])?$`, min: 1, max: 63, source: `https://docs.cloud.google.com/compute/docs/reference/rest/v1/backendServices/insert`},
	"google_compute_disk":                    {re: `^[a-z]([-a-z0-9]{0,61}[a-z0-9])?$`, min: 1, max: 63, source: `https://docs.cloud.google.com/compute/docs/reference/rest/v1/disks/insert`},
	"google_compute_firewall":                {re: `^[a-z]([-a-z0-9]{0,61}[a-z0-9])?$`, min: 1, max: 63, source: `https://docs.cloud.google.com/compute/docs/reference/rest/v1/firewalls/insert`},
	"google_compute_forwarding_rule":         {re: `^[a-z]([-a-z0-9]{0,61}[a-z0-9])?$`, min: 1, max: 63, source: `https://docs.cloud.google.com/compute/docs/reference/rest/v1/forwardingRules/insert`},
	"google_compute_global_address":          {re: `^[a-z]([-a-z0-9]{0,61}[a-z0-9])?$`, min: 1, max: 63, source: `https://docs.cloud.google.com/compute/docs/reference/rest/v1/globalAddresses/insert`},
	"google_compute_image":                   {re: `^[a-z]([-a-z0-9]{0,61}[a-z0-9])?$`, min: 1, max: 63, source: `https://docs.cloud.google.com/compute/docs/reference/rest/v1/images/insert`},
	"google_compute_instance":                {re: `^[a-z]([-a-z0-9]{0,61}[a-z0-9])?$`, min: 1, max: 63, source: `https://docs.cloud.google.com/compute/docs/reference/rest/v1/instances/insert`},
	"google_compute_instance_group":          {re: `^[a-z]([-a-z0-9]{0,61}[a-z0-9])?$`, min: 1, max: 63, source: `https://docs.cloud.google.com/compute/docs/reference/rest/v1/instanceGroups/insert`},
	"google_compute_instance_template":       {re: `^[a-z]([-a-z0-9]{0,61}[a-z0-9])?$`, min: 1, max: 63, source: `https://docs.cloud.google.com/compute/docs/reference/rest/v1/instanceTemplates/insert`},
	"google_compute_network":                 {re: `^[a-z]([-a-z0-9]{0,61}[a-z0-9])?$`, min: 1, max: 63, source: `https://docs.cloud.google.com/compute/docs/reference/rest/v1/networks/insert`},
	"google_compute_router":                  {re: `^[a-z]([-a-z0-9]{0,61}[a-z0-9])?$`, min: 1, max: 63, source: `https://docs.cloud.google.com/compute/docs/reference/rest/v1/routers/insert`},
	"google_compute_snapshot":                {re: `^[a-z]([-a-z0-9]{0,61}[a-z0-9])?$`, min: 1, max: 63, source: `https://docs.cloud.google.com/compute/docs/reference/rest/v1/snapshots/insert`},
	"google_compute_ssl_certificate":         {re: `^[a-z]([-a-z0-9]{0,61}[a-z0-9])?$`, min: 1, max: 63, source: `https://docs.cloud.google.com/compute/docs/reference/rest/v1/sslCertificates/insert`},
	"google_compute_subnetwork":              {re: `^[a-z]([-a-z0-9]{0,61}[a-z0-9])?$`, min: 1, max: 63, source: `https://docs.cloud.google.com/compute/docs/reference/rest/v1/subnetworks/insert`},
	"google_compute_target_http_proxy":       {re: `^[a-z]([-a-z0-9]{0,61}[a-z0-9])?$`, min: 1, max: 63, source: `https://docs.cloud.google.com/compute/docs/reference/rest/v1/targetHttpProxies/insert`},
	"google_compute_target_https_proxy":      {re: `^[a-z]([-a-z0-9]{0,61}[a-z0-9])?$`, min: 1, max: 63, source: `https://docs.cloud.google.com/compute/docs/reference/rest/v1/targetHttpsProxies/insert`},
	"google_compute_url_map":                 {re: `^[a-z]([-a-z0-9]{0,61}[a-z0-9])?$`, min: 1, max: 63, source: `https://docs.cloud.google.com/compute/docs/reference/rest/v1/urlMaps/insert`},
	"google_container_cluster":               {re: `^[a-z]([-a-z0-9]{0,38}[a-z0-9])?$`, min: 1, max: 40, source: `https://docs.cloud.google.com/sdk/gcloud/reference/container/clusters/create`},
	"google_container_node_pool":             {re: ``, min: 0, max: 0, source: `https://docs.cloud.google.com/kubernetes-engine/docs/reference/rest/v1/projects.locations.clusters.nodePools`},
	"google_dataflow_job":                    {re: `^[a-z]([-a-z0-9]*[a-z0-9])?$`, min: 1, max: 1024, source: `https://docs.cloud.google.com/dataflow/docs/reference/rest/v1b3/projects.jobs`},
	"google_dataproc_cluster":                {re: `^[a-z]([-a-z0-9]{0,49}[a-z0-9])?$`, min: 1, max: 51, source: `https://docs.cloud.google.com/managed-spark/docs/reference/rest/v1/projects.regions.clusters`},
	"google_filestore_instance":              {re: `^[a-z]([-a-z0-9]{0,61}[a-z0-9])?$`, min: 1, max: 63, source: `https://docs.cloud.google.com/filestore/docs/creating-instances`},
	"google_firestore_database":              {re: `^[a-z][-a-z0-9]{2,61}[a-z0-9]$`, min: 4, max: 63, source: `https://docs.cloud.google.com/firestore/docs/reference/rest/v1/projects.databases/create`},
	"google_kms_crypto_key":                  {re: `^[a-zA-Z0-9_-]{1,63}$`, min: 1, max: 63, source: `https://docs.cloud.google.com/kms/docs/reference/rest/v1/projects.locations.keyRings.cryptoKeys/create`},
	"google_kms_key_ring":                    {re: `^[a-zA-Z0-9_-]{1,63}$`, min: 1, max: 63, source: `https://docs.cloud.google.com/kms/docs/reference/rest/v1/projects.locations.keyRings/create`},
	"google_logging_metric":                  {re: `^[-A-Za-z0-9_.,+!*',()%][-A-Za-z0-9_.,+!*',()%/]{0,99}$`, min: 1, max: 100, source: `https://docs.cloud.google.com/logging/docs/reference/v2/rest/v2/projects.metrics`},
	"google_monitoring_alert_policy":         {re: ``, min: 0, max: 512, source: `https://docs.cloud.google.com/monitoring/api/ref_v3/rest/v3/projects.alertPolicies`},
	"google_monitoring_dashboard":            {re: ``, min: 0, max: 0, source: `https://docs.cloud.google.com/monitoring/api/ref_v3/rest/v1/projects.dashboards`},
	"google_monitoring_notification_channel": {re: ``, min: 0, max: 512, source: `https://raw.githubusercontent.com/hashicorp/terraform-provider-google/main/website/docs/r/monitoring_notification_channel.html.markdown`},
	"google_project_iam_custom_role":         {re: `^[A-Za-z0-9_.]{3,64}$`, min: 3, max: 64, source: `https://docs.cloud.google.com/iam/docs/reference/rest/v1/projects.roles/create`},
	"google_pubsub_subscription":             {re: `^[A-Za-z][-A-Za-z0-9_.~+%]{2,254}$`, min: 3, max: 255, source: `https://docs.cloud.google.com/pubsub/docs/pubsub-basics`},
	"google_pubsub_topic":                    {re: `^[A-Za-z][-A-Za-z0-9_.~+%]{2,254}$`, min: 3, max: 255, source: `https://docs.cloud.google.com/pubsub/docs/pubsub-basics`},
	"google_secret_manager_secret":           {re: `^[-_a-zA-Z0-9]{1,255}$`, min: 1, max: 255, source: `https://docs.cloud.google.com/secret-manager/docs/reference/rest/v1/projects.secrets/create`},
	"google_service_account":                 {re: `^[a-z][-a-z0-9]{4,28}[a-z0-9]$`, min: 6, max: 30, source: `https://docs.cloud.google.com/iam/docs/reference/rest/v1/projects.serviceAccounts/create`},
	"google_spanner_database":                {re: `^[a-z][-_a-z0-9]{0,28}[a-z0-9]$`, min: 2, max: 30, source: `https://docs.cloud.google.com/spanner/docs/reference/rest/v1/projects.instances.databases/create`},
	"google_spanner_instance":                {re: `^[a-z][-a-z0-9]{0,62}[a-z0-9]$`, min: 2, max: 64, source: `https://docs.cloud.google.com/spanner/docs/reference/rest/v1/projects.instances/create`},
	"google_sql_database":                    {re: ``, min: 1, max: 64, source: `https://docs.cloud.google.com/sql/docs/mysql/create-manage-databases`},
	"google_sql_database_instance":           {re: `^[a-z][-a-z0-9]{0,97}$`, min: 1, max: 98, source: `https://docs.cloud.google.com/sql/docs/mysql/instance-settings`},
	"google_storage_bucket":                  {re: `^[a-z0-9][-_.a-z0-9]{1,61}[a-z0-9]$`, min: 3, max: 63, source: `https://docs.cloud.google.com/storage/docs/buckets`},
}

func TestBuiltinNamesFollowCloudRules(t *testing.T) {
	guide, err := os.ReadFile("../../templates/guides/built-in-patterns.md")
	if err != nil {
		t.Fatal(err)
	}
	_, unverified, _ := strings.Cut(string(guide), "## Not verified")
	all := Builtins()
	if len(cloudRules) != len(all) {
		t.Errorf("%d rules for %d patterns", len(cloudRules), len(all))
	}
	for key, pattern := range all {
		rule, ok := cloudRules[key]
		if !ok || rule.source == "" {
			t.Errorf("%s: no rule with a source", key)
			continue
		}
		if rule.re == "" && !strings.Contains(unverified, "`"+key+"`") {
			t.Errorf("%s: has no published rule and is not listed as not verified", key)
		}
		for _, withInstance := range []bool{true, false} {
			if !withInstance && !strings.Contains(pattern, "{instance}") {
				continue
			}
			name, err := Render(sampleLayer(key, withInstance), all)
			if err != nil {
				t.Errorf("%s: %v", key, err)
				continue
			}
			if rule.re != "" && !regexp.MustCompile(rule.re).MatchString(name) {
				t.Errorf("%s: %q does not match %s", key, name, rule.re)
			}
			if len(name) < rule.min || (rule.max > 0 && len(name) > rule.max) {
				t.Errorf("%s: %q has length %d, allowed %d to %d", key, name, len(name), rule.min, rule.max)
			}
			if rule.reserved != "" && strings.HasPrefix(name, rule.reserved) {
				t.Errorf("%s: %q starts with the reserved %q", key, name, rule.reserved)
			}
		}
	}
}
