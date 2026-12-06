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

variable "image" {
  description = "Container image to deploy"
  type        = string
  default     = "ghcr.io/JUDORAVI/deploy-guard:latest"
}

variable "container_port" {
  description = "Container listen port"
  type        = number
  default     = 8080
}

variable "cpu" {
  description = "Fargate task CPU units"
  type        = number
  default     = 256
}

variable "memory" {
  description = "Fargate task memory (MiB)"
  type        = number
  default     = 512
}

variable "desired_count" {
  description = "Number of tasks"
  type        = number
  default     = 2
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
