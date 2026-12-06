variable "region" {
  description = "AWS region"
  type        = string
  default     = "us-east-1"
}

variable "project" {
  description = "Project name used for resource prefixes"
  type        = string
  default     = "deploy-guard"
}

variable "environment" {
  description = "Deployment environment"
  type        = string
  default     = "dev"
}

variable "kubernetes_version" {
  description = "EKS control plane version"
  type        = string
  default     = "1.30"
}

variable "node_instance_types" {
  description = "Managed node group instance types"
  type        = list(string)
  default     = ["t3.small"]
}

variable "desired_size" {
  type    = number
  default = 2
}

variable "min_size" {
  type    = number
  default = 1
}

variable "max_size" {
  type    = number
  default = 4
}

variable "vpc_id" {
  description = "Existing VPC id (empty uses the default VPC)"
  type        = string
  default     = ""
}

variable "subnet_ids" {
  description = "Existing subnet ids (empty uses default VPC subnets)"
  type        = list(string)
  default     = []
}
