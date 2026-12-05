package esgen_test

import (
	"google.golang.org/protobuf/types/descriptorpb"
)

// sampleDescriptorSet builds a minimal FileDescriptorSet with a message and
// an RPC service.
func sampleDescriptorSet() *descriptorpb.FileDescriptorSet {
	labelOpt := descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum()
	typeStr := descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum()

	return &descriptorpb.FileDescriptorSet{
		File: []*descriptorpb.FileDescriptorProto{
			{
				Name:    new("greet/greet.proto"),
				Package: new("greet"),
				Syntax:  new("proto3"),
				MessageType: []*descriptorpb.DescriptorProto{
					{
						Name: new("HelloRequest"),
						Field: []*descriptorpb.FieldDescriptorProto{
							{
								Name:     new("name"),
								Number:   new(int32(1)),
								Label:    labelOpt,
								Type:     typeStr,
								JsonName: new("name"),
							},
						},
					},
					{
						Name: new("HelloResponse"),
						Field: []*descriptorpb.FieldDescriptorProto{
							{
								Name:     new("message"),
								Number:   new(int32(1)),
								Label:    labelOpt,
								Type:     typeStr,
								JsonName: new("message"),
							},
						},
					},
				},
				Service: []*descriptorpb.ServiceDescriptorProto{
					{
						Name: new("GreetService"),
						Method: []*descriptorpb.MethodDescriptorProto{
							{
								Name:       new("SayHello"),
								InputType:  new(".greet.HelloRequest"),
								OutputType: new(".greet.HelloResponse"),
							},
						},
					},
				},
			},
		},
	}
}
