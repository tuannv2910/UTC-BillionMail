package batch_mail

import (
	"billionmail-core/api/batch_mail/v1"
	"billionmail-core/internal/consts"
	"billionmail-core/internal/service/batch_mail"
	"billionmail-core/internal/service/public"
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"time"
)

func (c *ControllerV1) ResumeTask(ctx context.Context, req *v1.ResumeTaskReq) (res *v1.ResumeTaskRes, err error) {
	res = &v1.ResumeTaskRes{}

	// validate task info
	taskInfo, err := batch_mail.GetTaskInfo(ctx, req.TaskId)
	if err != nil {
		res.Code = 500
		res.SetError(gerror.New(public.LangCtx(ctx, "Failed to get task information: {}", err.Error())))
		return
	}

	if taskInfo == nil || taskInfo.Id == 0 {
		res.Code = 404
		res.SetError(gerror.New(public.LangCtx(ctx, "Task not found: {}", req.TaskId)))
		return
	}

	if taskInfo.TaskProcess == batch_mail.TaskProcessCompleted {
		res.Code = 400
		res.SetError(gerror.New(public.LangCtx(ctx, "The campaign has already completed and cannot be resumed")))
		return
	}

	// if task is not paused, return success directly
	if taskInfo.Pause == 0 {
		res.SetSuccess(public.LangCtx(ctx, "Task is already running"))
		return
	}

	// a campaign whose template was deleted would fail again right away
	if !batch_mail.TemplateExists(ctx, taskInfo.TemplateId) {
		res.Code = 400
		res.SetError(gerror.New(public.LangCtx(ctx, "The template of this campaign no longer exists. Edit the campaign and choose another template first")))
		return
	}

	// get task executor
	executor := batch_mail.GetTaskExecutor(req.TaskId)
	if executor == nil && int64(taskInfo.StartTime) > time.Now().Unix() {
		// paused before its scheduled time: hand it back to the scheduler instead of sending now
		if err := batch_mail.RequeueTask(ctx, req.TaskId); err != nil {
			res.Code = 500
			res.SetError(gerror.New(public.LangCtx(ctx, "Failed to resume task: {}", err.Error())))
			return nil, err
		}
	} else if executor == nil {
		// no active executor, update database status directly
		if err := batch_mail.UpdateTaskPauseStatus(ctx, req.TaskId, false); err != nil {
			res.Code = 500
			res.SetError(gerror.New(public.LangCtx(ctx, "Failed to resume task: {}", err.Error())))
			return nil, err
		}

		// trigger new task processing
		go func() {
			// create new executor and process task
			newExecutor := batch_mail.GetOrCreateTaskExecutor(context.Background(), req.TaskId)
			batch_mail.RegisterTaskExecutor(req.TaskId, newExecutor)
			if err := newExecutor.ProcessTask(context.Background()); err != nil {
				g.Log().Errorf(context.Background(), "Failed to process resumed task: %v", err)
			}
		}()
	} else {
		// resume task through executor
		if err := executor.ResumeTask(req.TaskId); err != nil {
			res.Code = 500
			res.SetError(gerror.New(public.LangCtx(ctx, "Failed to resume task: {}", err.Error())))
			return nil, err
		}
	}

	_ = public.WriteLog(ctx, public.LogParams{
		Type: consts.LOGTYPE.Task,
		Log:  "Resumed Task :" + taskInfo.Subject + " successfully",
		Data: taskInfo,
	})

	res.SetSuccess(public.LangCtx(ctx, "Task resumed successfully"))
	return
}
