package api

import (
	"context"
	"fmt"
	"testnotes/cmd/back/internal/app"
	pb "testnotes/pkg/api/proto/v1"

	"github.com/gofrs/uuid/v5"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Repository interface {
	GetNoteFromDB(ctx context.Context, note app.Note) (app.Note, error)
	GetNotesFromDB(ctx context.Context) ([]app.Note, error)
	DeleteNoteFromDB(ctx context.Context, note app.Note) error
	AddNoteToDB(ctx context.Context, note app.Note) (app.Note, error)
}

type GrpcServer struct {
	Database Repository
}

func (s GrpcServer) GetNote(ctx context.Context, request *pb.GetNoteRequest) (*pb.GetNoteResponse, error) {
	newNote := app.Note{
		Id: uuid.FromStringOrNil(request.Id),
	}
	note, err := s.Database.GetNoteFromDB(ctx, newNote)
	if err != nil {
		return nil, fmt.Errorf("GetNoteFromDB: %w", err)
	}
	return &pb.GetNoteResponse{
		Note: &pb.Note{
			Id:        newNote.Id.String(),
			Text:      note.Text,
			CreatedAt: timestamppb.New(note.CreatedAt),
		},
	}, nil
}
func (s GrpcServer) GetNotes(ctx context.Context, request *pb.GetNotesRequest) (*pb.GetNotesResponse, error) {
	var pbNotes []*pb.Note
	notes, err := s.Database.GetNotesFromDB(ctx)
	if err != nil {
		return nil, fmt.Errorf("GetNotesFromDB: %w", err)
	}
	pbNotes = make([]*pb.Note, len(notes))
	for i := range notes {
		pbNotes[i] = toNote(notes[i])
	}

	return &pb.GetNotesResponse{Notes: pbNotes}, nil
}
func (s GrpcServer) DeleteNote(ctx context.Context, request *pb.DeleteNoteRequest) (*pb.DeleteNoteResponse, error) {
	newNote := app.Note{
		Id: uuid.FromStringOrNil(request.Id),
	}
	err := s.Database.DeleteNoteFromDB(ctx, newNote)
	if err != nil {
		return nil, fmt.Errorf("DeleteNoteFromDB: %w", err)
	}
	return &pb.DeleteNoteResponse{}, nil
}
func (s GrpcServer) AddNote(ctx context.Context, request *pb.AddNoteRequest) (*pb.AddNoteResponse, error) {
	newNote := app.Note{
		Text: request.Text,
	}
	note, err := s.Database.AddNoteToDB(ctx, newNote)
	if err != nil {
		return nil, fmt.Errorf("AddNoteToDB: %w", err)
	}
	return &pb.AddNoteResponse{
		Note: &pb.Note{
			Id:        newNote.Id.String(),
			Text:      note.Text,
			CreatedAt: timestamppb.New(note.CreatedAt),
		},
	}, nil
}

func toNote(t app.Note) *pb.Note {
	return &pb.Note{
		Id:        t.Id.String(),
		Text:      t.Text,
		CreatedAt: timestamppb.New(t.CreatedAt),
		UpdatedAt: timestamppb.New(t.UpdatedAt),
	}
}
